[CmdletBinding()]
param(
    # 媒体工具输出目录；默认 dist/desktop/tools。
    [string]$ToolsDir,

    # Temurin 17 JRE 输出目录；默认 dist/desktop/jre。
    [string]$JreDir,

    # 锁文件；默认与本脚本同目录的 tools.lock.json。
    [string]$LockFile,

    # 下载缓存目录；默认 dist/desktop/.cache。
    [string]$CacheDir,

    # 只处理媒体工具。
    [switch]$SkipJre,

    # 只处理 JRE。
    [switch]$SkipTools
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
# 统一 UTF-8 控制台输出，避免中文提示在旧代码页下乱码。
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
$OutputEncoding = [System.Text.Encoding]::UTF8
# 原生命令写入 stderr 时不要升级为终止错误。
$PSNativeCommandUseErrorActionPreference = $false

function Fail {
    param([string]$Message)
    [Console]::Error.WriteLine("错误：$Message")
    exit 1
}

# 脚本位于 scripts/release/desktop，向上三级即发布仓库根目录。
$ReleaseRoot = (Resolve-Path -LiteralPath (Join-Path $PSScriptRoot '..\..\..')).Path
if ([string]::IsNullOrWhiteSpace($LockFile)) {
    $LockFile = Join-Path $PSScriptRoot 'tools.lock.json'
}
if ([string]::IsNullOrWhiteSpace($ToolsDir)) {
    $ToolsDir = Join-Path $ReleaseRoot 'dist\desktop\tools'
}
if ([string]::IsNullOrWhiteSpace($JreDir)) {
    $JreDir = Join-Path $ReleaseRoot 'dist\desktop\jre'
}
if ([string]::IsNullOrWhiteSpace($CacheDir)) {
    $CacheDir = Join-Path $ReleaseRoot 'dist\desktop\.cache'
}

if (-not (Test-Path -LiteralPath $LockFile -PathType Leaf)) {
    Fail "找不到锁文件：$LockFile"
}

function Resolve-DirPath {
    param([string]$Path)
    if (-not (Test-Path -LiteralPath $Path -PathType Container)) {
        New-Item -ItemType Directory -Force -Path $Path | Out-Null
    }
    return (Resolve-Path -LiteralPath $Path).Path
}

function Get-Sha256 {
    param([string]$Path)
    return (Get-FileHash -Algorithm SHA256 -LiteralPath $Path).Hash.ToLowerInvariant()
}

function Get-VerifiedFile {
    param(
        [string]$Url,
        [string]$Sha256,
        [string]$Label,
        [string]$Destination
    )
    if (Test-Path -LiteralPath $Destination -PathType Leaf) {
        if ((Get-Sha256 $Destination) -eq $Sha256) {
            Write-Host "复用已下载：$Destination"
            return
        }
        Remove-Item -LiteralPath $Destination -Force
    }
    New-Item -ItemType Directory -Force -Path (Split-Path -Parent $Destination) | Out-Null
    $temp = "$Destination.part"
    Write-Host "下载 $Url"
    Invoke-WebRequest -Uri $Url -OutFile $temp
    $actual = Get-Sha256 $temp
    if ($actual -ne $Sha256) {
        Remove-Item -LiteralPath $temp -Force -ErrorAction SilentlyContinue
        Fail "$Label SHA-256 校验失败：期望 $Sha256，实际 $actual"
    }
    Move-Item -LiteralPath $temp -Destination $Destination -Force
    Write-Host "✓ $Label SHA-256 通过"
}

function Expand-ZipStripTop {
    param(
        [string]$ZipPath,
        [string]$Destination
    )
    $temp = Join-Path $script:CacheDir ('extract-' + [guid]::NewGuid().ToString('N'))
    try {
        Expand-Archive -LiteralPath $ZipPath -DestinationPath $temp -Force
        $entries = @(Get-ChildItem -LiteralPath $temp -Force)
        if ($entries.Count -eq 1 -and $entries[0].PSIsContainer) {
            $source = $entries[0].FullName
        } else {
            $source = $temp
        }
        if (Test-Path -LiteralPath $Destination) {
            Remove-Item -LiteralPath $Destination -Recurse -Force
        }
        New-Item -ItemType Directory -Force -Path $Destination | Out-Null
        Get-ChildItem -LiteralPath $source -Force | Move-Item -Destination $Destination -Force
    } finally {
        Remove-Item -LiteralPath $temp -Recurse -Force -ErrorAction SilentlyContinue
    }
}

function Get-ReleaseValue {
    param(
        [string]$Path,
        [string]$Key
    )
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        return $null
    }
    $text = Get-Content -Raw -LiteralPath $Path
    $pattern = [regex]::Escape($Key) + '="([^"]+)"'
    if ($text -match $pattern) {
        return $Matches[1]
    }
    return $null
}

function Test-ToolVersion {
    param(
        [string]$Exe,
        [string]$Expected
    )
    if (-not (Test-Path -LiteralPath $Exe -PathType Leaf)) {
        return $false
    }
    try {
        $out = (& $Exe -version 2>&1 | Out-String)
    } catch {
        return $false
    }
    return $out.Contains($Expected)
}

$lock = Get-Content -Raw -LiteralPath $LockFile | ConvertFrom-Json
$CacheDir = Resolve-DirPath $CacheDir
$ToolsDir = Resolve-DirPath $ToolsDir
$JreDir = Resolve-DirPath $JreDir

$ffmpegVersion = [string]$lock.mediaToolSources.ffmpeg.version
$webpVersion = [string]$lock.mediaToolSources.libwebp.version
$jpegVersion = [string]$lock.mediaToolSources.libjpegTurbo.version

Write-Host "锁文件：$LockFile"

if (-not $SkipJre) {
    $jre = $lock.windows.jre
    if ($null -eq $jre) {
        Fail '锁文件缺少 windows.jre。'
    }
    if ([string]$jre.archiveType -ne 'zip') {
        Fail "不支持的 Windows JRE 归档类型：$($jre.archiveType)"
    }
    $expectedImpl = [string]$jre.implementorVersion
    $expectedOs = [string]$jre.osName
    $expectedVersion = [string]$jre.version
    $javaExe = Join-Path $JreDir 'bin\java.exe'
    $releaseFile = Join-Path $JreDir 'release'

    $current = $false
    if ((Test-Path -LiteralPath $javaExe -PathType Leaf) -and (Test-Path -LiteralPath $releaseFile -PathType Leaf)) {
        $impl = Get-ReleaseValue -Path $releaseFile -Key 'IMPLEMENTOR_VERSION'
        $os = Get-ReleaseValue -Path $releaseFile -Key 'OS_NAME'
        if ($impl -eq $expectedImpl -and $os -eq $expectedOs) {
            $current = $true
        }
    }

    if ($current) {
        Write-Host "Windows JRE 已存在且版本匹配（$expectedVersion），跳过下载。"
    } else {
        $cacheFile = Join-Path $CacheDir ("jre-windows-" + $expectedVersion + ".zip")
        Get-VerifiedFile -Url ([string]$jre.url) -Sha256 ([string]$jre.sha256) -Label "Temurin Windows JRE $expectedVersion" -Destination $cacheFile
        Expand-ZipStripTop -ZipPath $cacheFile -Destination $JreDir
    }

    if (-not (Test-Path -LiteralPath $javaExe -PathType Leaf)) {
        Fail "Windows JRE 缺少 bin\java.exe：$JreDir"
    }
    $javaOut = (& $javaExe -version 2>&1 | Out-String)
    Write-Host $javaOut.Trim()
    if (-not $javaOut.Contains($expectedVersion)) {
        Fail "Windows JRE java -version 未报告 $expectedVersion"
    }
    Write-Host "✓ Windows JRE $expectedVersion 可执行"
}

if (-not $SkipTools) {
    $mediaTools = $lock.windows.mediaTools
    if ($null -eq $mediaTools) {
        Fail '锁文件缺少 windows.mediaTools。'
    }
    $strategy = [string]$mediaTools.strategy
    $expectedTools = [ordered]@{
        'ffmpeg.exe'  = $ffmpegVersion
        'ffprobe.exe' = $ffmpegVersion
        'cwebp.exe'   = $webpVersion
        'dwebp.exe'   = $webpVersion
        'djpeg.exe'   = $jpegVersion
    }

    $missing = @()
    foreach ($name in $expectedTools.Keys) {
        $toolPath = Join-Path $ToolsDir $name
        if (-not (Test-ToolVersion -Exe $toolPath -Expected $expectedTools[$name])) {
            $missing += $name
        }
    }

    if ($missing.Count -eq 0) {
        Write-Host "Windows 媒体工具已存在且版本匹配：$ToolsDir"
        foreach ($name in $expectedTools.Keys) {
            Write-Host ("  {0} ({1})" -f $name, $expectedTools[$name])
        }
    } elseif ($strategy -eq 'msys2') {
        $missingText = $missing -join '、'
        Fail ("Windows 媒体工具采用 tools.lock.json 记录的 msys2 构建策略，本脚本不会下载未固定校验和的预编译件。" +
            "缺少或版本不匹配：$missingText。" +
            "请使用 CI media-tools-windows job 按 mediaToolSources 固定源码构建的产物填充 -ToolsDir（$ToolsDir）后重试；" +
            "仅校验 JRE 时可加 -SkipTools。")
    } else {
        Fail "不支持的 Windows 媒体工具策略：$strategy（不会回退到未固定校验和的下载）。"
    }
}

Write-Host "完成："
Write-Host "  tools: $ToolsDir"
Write-Host "  jre:   $JreDir"
