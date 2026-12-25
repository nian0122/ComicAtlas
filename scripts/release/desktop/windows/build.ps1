[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$Version,

    [Parameter(Mandatory = $true)]
    [string]$ToolsDir,

    [Parameter(Mandatory = $true)]
    [string]$JreDir,

    [Parameter(Mandatory = $true)]
    [string]$MihonJar,

    [Parameter(Mandatory = $true)]
    [string]$CloudStreamJar,

    [Parameter(Mandatory = $true)]
    [string]$InnoSetup,

    # 本地验证时可显式指定 Git Bash；CI 的 Windows runner 直接把 Git Bash 放进 PATH。
    [string]$BashPath
)

$ErrorActionPreference = 'Stop'

function Fail {
    param([string]$Message)
    [Console]::Error.WriteLine("错误：$Message")
    exit 1
}

function Resolve-RequiredDirectory {
    param([string]$Path, [string]$Label)
    if ([string]::IsNullOrWhiteSpace($Path)) {
        Fail "必须提供 $Label。"
    }
    if (-not (Test-Path -LiteralPath $Path -PathType Container)) {
        Fail "$Label 不存在或不是目录：$Path"
    }
    return (Resolve-Path -LiteralPath $Path).Path
}

function Resolve-RequiredFile {
    param([string]$Path, [string]$Label)
    if ([string]::IsNullOrWhiteSpace($Path)) {
        Fail "必须提供 $Label。"
    }
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        Fail "$Label 不存在或不是文件：$Path"
    }
    return (Resolve-Path -LiteralPath $Path).Path
}

function Write-Utf8NoBom {
    param([string]$Path, [string]$Content)
    $encoding = New-Object System.Text.UTF8Encoding($false)
    [System.IO.File]::WriteAllText($Path, $Content, $encoding)
}

# 脚本位于 scripts/release/desktop/windows，向上四级即发布仓库根目录。
$ReleaseRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..\..\..\..')).Path
$StagingDir = Join-Path $ReleaseRoot 'dist\desktop\windows\ComicAtlas'
$OutputDir = Join-Path $ReleaseRoot 'dist\desktop\windows'
$IssPath = Join-Path $PSScriptRoot 'ComicAtlas.iss'

if ($Version -notmatch '^\d+\.\d+\.\d+([-.+][0-9A-Za-z.+-]+)?$') {
    Fail "版本号格式无效：$Version（示例：0.1.0）。"
}

$ToolsDir = Resolve-RequiredDirectory -Path $ToolsDir -Label '工具目录 -ToolsDir'
$JreDir = Resolve-RequiredDirectory -Path $JreDir -Label 'JRE 目录 -JreDir'
$MihonJar = Resolve-RequiredFile -Path $MihonJar -Label 'Mihon 宿主 -MihonJar'
$CloudStreamJar = Resolve-RequiredFile -Path $CloudStreamJar -Label 'CloudStream 宿主 -CloudStreamJar'

$requiredTools = @('ffmpeg.exe', 'ffprobe.exe', 'cwebp.exe', 'dwebp.exe', 'djpeg.exe')
foreach ($tool in $requiredTools) {
    $toolPath = Join-Path $ToolsDir $tool
    if (-not (Test-Path -LiteralPath $toolPath -PathType Leaf)) {
        Fail "工具目录缺少 $tool：$ToolsDir"
    }
}
$javaPath = Join-Path $JreDir 'bin\java.exe'
if (-not (Test-Path -LiteralPath $javaPath -PathType Leaf)) {
    Fail "JRE 目录缺少 bin\java.exe：$JreDir"
}
$jreReleasePath = Join-Path $JreDir 'release'
if (-not (Test-Path -LiteralPath $jreReleasePath -PathType Leaf)) {
    Fail "JRE 目录缺少 release：$JreDir"
}
$jreVersionMatch = [regex]::Match((Get-Content -LiteralPath $jreReleasePath -Raw), '(?m)^JAVA_VERSION="([^"]+)"')
$jreMajor = 0
if (-not $jreVersionMatch.Success -or -not [int]::TryParse($jreVersionMatch.Groups[1].Value.Split('.')[0], [ref]$jreMajor) -or $jreMajor -lt 21) {
    Fail "桌面安装包需要 Java 21 或更高运行时：$JreDir"
}

$iconPath = Join-Path $ReleaseRoot 'go\cmd\desktop-tray\assets\icon.ico'
if (-not (Test-Path -LiteralPath $iconPath -PathType Leaf)) {
    Fail "缺少托盘图标：$iconPath"
}
$rootLicense = Join-Path $ReleaseRoot 'LICENSE'
if (-not (Test-Path -LiteralPath $rootLicense -PathType Leaf)) {
    Fail "缺少仓库许可证文件：$rootLicense"
}
$mihonLicenseDir = Join-Path $ReleaseRoot 'go\services\mihon-host\licenses'
if (-not (Test-Path -LiteralPath $mihonLicenseDir -PathType Container)) {
    Fail "缺少 Mihon 许可目录：$mihonLicenseDir"
}
$cloudStreamLicenseDir = Join-Path $ReleaseRoot 'go\services\cloudstream-host'
$cloudStreamLicenseFiles = @(
    'LICENSE',
    'THIRD_PARTY_NOTICES.md',
    'TRADEMARK.md',
    'third_party\UPSTREAM.md',
    'third_party\cloudstream\LICENSE',
    'third_party\nicehttp\LICENSE'
)
foreach ($licenseFile in $cloudStreamLicenseFiles) {
    if (-not (Test-Path -LiteralPath (Join-Path $cloudStreamLicenseDir $licenseFile) -PathType Leaf)) {
        Fail "缺少 CloudStream 许可文件：$cloudStreamLicenseDir\$licenseFile"
    }
}
$windowsLicenseDir = Join-Path $PSScriptRoot 'licenses'
if (-not (Test-Path -LiteralPath $windowsLicenseDir -PathType Container)) {
    Fail "缺少 Windows 许可目录：$windowsLicenseDir"
}
$webIndex = Join-Path $ReleaseRoot 'web\dist\index.html'
if (-not (Test-Path -LiteralPath $webIndex -PathType Leaf)) {
    Fail "缺少已构建的前端资源：$webIndex（请先运行 Task 9 的前端构建）。"
}

$innoExe = $InnoSetup
if (-not (Test-Path -LiteralPath $innoExe -PathType Leaf)) {
    $innoCommand = Get-Command $innoExe -ErrorAction SilentlyContinue
    if ($null -eq $innoCommand) {
        Fail "找不到 Inno Setup 编译器 -InnoSetup：$InnoSetup"
    }
    $innoExe = $innoCommand.Source
}
$innoExe = (Resolve-Path -LiteralPath $innoExe).Path

$bashExe = $BashPath
if ([string]::IsNullOrWhiteSpace($bashExe)) {
    # 优先使用 git 自带的 Git Bash，避免误用 C:\Windows\System32\bash.exe（WSL）。
    $gitCommand = Get-Command git -ErrorAction SilentlyContinue
    if ($null -ne $gitCommand) {
        $gitRoot = Split-Path -Parent (Split-Path -Parent $gitCommand.Source)
        $gitBash = Join-Path $gitRoot 'bin\bash.exe'
        if (Test-Path -LiteralPath $gitBash -PathType Leaf) {
            $bashExe = $gitBash
        }
    }
}
if ([string]::IsNullOrWhiteSpace($bashExe)) {
    $bashCommand = Get-Command bash -ErrorAction SilentlyContinue
    if (($null -ne $bashCommand) -and ($bashCommand.Source -notmatch '\\System32\\')) {
        $bashExe = $bashCommand.Source
    }
}
if ([string]::IsNullOrWhiteSpace($bashExe) -or -not (Test-Path -LiteralPath $bashExe -PathType Leaf)) {
    Fail '找不到 Git Bash。请通过 -BashPath 指定（例如 E:\Software\Git\bin\bash.exe）。'
}
$bashExe = (Resolve-Path -LiteralPath $bashExe).Path

if ($null -eq (Get-Command go -ErrorAction SilentlyContinue)) {
    Fail '找不到 Go 工具链，请确认 go 已在 PATH 中。'
}
if ($null -eq (Get-Command git -ErrorAction SilentlyContinue)) {
    Fail '找不到 Git，请确认 git 已在 PATH 中。'
}

# 清理旧的暂存目录，避免上一次构建的残留文件混入安装包。
if (Test-Path -LiteralPath $StagingDir) {
    Remove-Item -LiteralPath $StagingDir -Recurse -Force
}
New-Item -ItemType Directory -Path $StagingDir -Force | Out-Null
New-Item -ItemType Directory -Path $OutputDir -Force | Out-Null

Write-Output '==> 准备前端资源（build-assets.sh --skip-build）'
Push-Location -LiteralPath $ReleaseRoot
try {
    & $bashExe 'scripts/release/desktop/build-assets.sh' '--skip-build'
    if ($LASTEXITCODE -ne 0) {
        Fail "前端资源准备失败：scripts/release/desktop/build-assets.sh 返回退出码 $LASTEXITCODE。"
    }
}
finally {
    Pop-Location
}

Write-Output '==> 构建桌面后端 comicatlas.exe'
Push-Location -LiteralPath (Join-Path $ReleaseRoot 'go')
try {
    & go build -tags desktop -trimpath -ldflags '-s -w' -o '..\dist\desktop\windows\ComicAtlas\comicatlas.exe' ./cmd/comicatlas
    if ($LASTEXITCODE -ne 0) {
        Fail "后端构建失败：go build ./cmd/comicatlas 返回退出码 $LASTEXITCODE。"
    }
}
finally {
    Pop-Location
}
$backendExe = Join-Path $StagingDir 'comicatlas.exe'
if (-not (Test-Path -LiteralPath $backendExe -PathType Leaf)) {
    Fail "后端构建未生成 comicatlas.exe：$backendExe"
}

Write-Output '==> 构建托盘 comicatlas-tray.exe'
$trayExe = Join-Path $StagingDir 'comicatlas-tray.exe'
Push-Location -LiteralPath (Join-Path $ReleaseRoot 'go\cmd\desktop-tray')
try {
    & go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$Version" -o $trayExe .
    if ($LASTEXITCODE -ne 0) {
        Fail "托盘构建失败：go build ./cmd/desktop-tray 返回退出码 $LASTEXITCODE。"
    }
}
finally {
    Pop-Location
}
if (-not (Test-Path -LiteralPath $trayExe -PathType Leaf)) {
    Fail "托盘构建未生成 comicatlas-tray.exe：$trayExe"
}

Write-Output '==> 暂存 tools/ 和 jre/'
$toolsStage = Join-Path $StagingDir 'tools'
$jreStage = Join-Path $StagingDir 'jre'
New-Item -ItemType Directory -Path $toolsStage -Force | Out-Null
New-Item -ItemType Directory -Path $jreStage -Force | Out-Null
Get-ChildItem -LiteralPath $ToolsDir -Force | Copy-Item -Destination $toolsStage -Recurse -Force
Get-ChildItem -LiteralPath $JreDir -Force | Copy-Item -Destination $jreStage -Recurse -Force

Write-Output '==> 暂存 Mihon 宿主、CloudStream 宿主、图标与许可证'
Copy-Item -LiteralPath $MihonJar -Destination (Join-Path $StagingDir 'mihon-host.jar') -Force
Copy-Item -LiteralPath $CloudStreamJar -Destination (Join-Path $StagingDir 'cloudstream-host.jar') -Force
Copy-Item -LiteralPath $iconPath -Destination (Join-Path $StagingDir 'icon.ico') -Force

$licensesStage = Join-Path $StagingDir 'licenses'
$mihonLicenseStage = Join-Path $licensesStage 'mihon-host'
New-Item -ItemType Directory -Path $mihonLicenseStage -Force | Out-Null
Copy-Item -LiteralPath $rootLicense -Destination (Join-Path $licensesStage 'LICENSE') -Force
Get-ChildItem -LiteralPath $mihonLicenseDir -Force | Copy-Item -Destination $mihonLicenseStage -Recurse -Force
$cloudStreamLicenseStage = Join-Path $licensesStage 'cloudstream-host'
foreach ($licenseFile in $cloudStreamLicenseFiles) {
    $licenseTarget = Join-Path $cloudStreamLicenseStage $licenseFile
    New-Item -ItemType Directory -Path (Split-Path -Parent $licenseTarget) -Force | Out-Null
    Copy-Item -LiteralPath (Join-Path $cloudStreamLicenseDir $licenseFile) -Destination $licenseTarget -Force
}
# windows/licenses 下的 README 以及 Task 12 后续补齐的工具/JRE 许可文本。
Get-ChildItem -LiteralPath $windowsLicenseDir -Force | Copy-Item -Destination $licensesStage -Recurse -Force

Write-Output '==> 写入 VERSION 与 build-info.json'
Write-Utf8NoBom -Path (Join-Path $StagingDir 'VERSION') -Content $Version

$releaseCommit = (& git -C $ReleaseRoot rev-parse HEAD)
if ($LASTEXITCODE -ne 0) {
    Fail "无法读取发布仓库提交：git -C $ReleaseRoot rev-parse HEAD 失败。"
}
$buildInfo = [ordered]@{
    version       = $Version
    builtAt       = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ssZ')
    releaseCommit = $releaseCommit.Trim()
    tools         = [ordered]@{
        source = $ToolsDir
        files  = $requiredTools
    }
    jre           = [ordered]@{
        source = $JreDir
        name   = (Split-Path -Leaf $JreDir)
    }
    mihonHost     = [ordered]@{
        source = $MihonJar
        name   = (Split-Path -Leaf $MihonJar)
    }
    cloudStreamHost = [ordered]@{
        source = $CloudStreamJar
        name   = (Split-Path -Leaf $CloudStreamJar)
    }
}
Write-Utf8NoBom -Path (Join-Path $StagingDir 'build-info.json') -Content (($buildInfo | ConvertTo-Json -Depth 6) + "`n")

Write-Output '==> 编译 Inno Setup 安装包'
& $innoExe "/DVersion=$Version" "/DStagingDir=$StagingDir" $IssPath
if ($LASTEXITCODE -ne 0) {
    Fail "Inno Setup 编译失败：$innoExe 返回退出码 $LASTEXITCODE。"
}

$setupPath = Join-Path $OutputDir "ComicAtlas-Setup-$Version-windows-x64.exe"
if (-not (Test-Path -LiteralPath $setupPath -PathType Leaf)) {
    Fail "Inno Setup 未生成预期安装包：$setupPath"
}

Write-Output "完成：$setupPath"
