; ComicAtlas Windows 按用户安装器。
; 由 build.ps1 传入 /DVersion=<版本> /DStagingDir=<暂存目录>。
; 安装器不请求管理员权限，程序写入 %LOCALAPPDATA%\Programs\ComicAtlas。

#ifndef Version
  #define Version "0.1.0"
#endif

#ifndef StagingDir
  #define StagingDir "..\..\..\..\dist\desktop\windows\ComicAtlas"
#endif

[Setup]
AppId={{9E6B9C2F-4A5D-4C71-9D0E-3B2A7F1C8D64}
AppName=ComicAtlas
AppVersion={#Version}
DefaultDirName={localappdata}\Programs\ComicAtlas
DefaultGroupName=ComicAtlas
DisableProgramGroupPage=yes
DisableDirPage=no
PrivilegesRequired=lowest
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
OutputDir=..\..\..\..\dist\desktop\windows
OutputBaseFilename=ComicAtlas-Setup-{#Version}-windows-x64
SetupIconFile={#StagingDir}\icon.ico
UninstallDisplayIcon={app}\comicatlas-tray.exe
Compression=lzma2/ultra64
SolidCompression=yes
WizardStyle=modern

[Files]
Source: "{#StagingDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Tasks]
Name: "autostart"; Description: "登录 Windows 时启动 ComicAtlas"; GroupDescription: "附加任务："; Flags: checkedonce
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加任务："; Flags: unchecked

[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueType: string; ValueName: "ComicAtlas"; ValueData: """{app}\comicatlas-tray.exe"" --autostart"; Flags: uninsdeletevalue; Tasks: autostart

[Icons]
Name: "{group}\ComicAtlas"; Filename: "{app}\comicatlas-tray.exe"; WorkingDir: "{app}"; IconFilename: "{app}\icon.ico"; Comment: "ComicAtlas 桌面客户端"
Name: "{group}\卸载 ComicAtlas"; Filename: "{uninstallexe}"
Name: "{autodesktop}\ComicAtlas"; Filename: "{app}\comicatlas-tray.exe"; WorkingDir: "{app}"; IconFilename: "{app}\icon.ico"; Tasks: desktopicon

[Run]
Filename: "{app}\comicatlas-tray.exe"; WorkingDir: "{app}"; Description: "启动 ComicAtlas"; Flags: nowait postinstall skipifsilent

[UninstallRun]
Filename: "{app}\comicatlas-tray.exe"; Parameters: "--stop"; WorkingDir: "{app}"; Flags: runhidden; RunOnceId: "StopTray"

[Code]
function NormalizeDir(const Dir: String): String;
begin
  Result := RemoveBackslashUnlessRoot(Dir);
end;

function DirIsWithin(const Dir, Base: String): Boolean;
var
  NormalizedDir, NormalizedBase: String;
begin
  NormalizedDir := LowerCase(NormalizeDir(Dir));
  NormalizedBase := LowerCase(NormalizeDir(Base));
  Result := False;
  if NormalizedBase = '' then
    Exit;
  if NormalizedDir = NormalizedBase then
  begin
    Result := True;
    Exit;
  end;
  if NormalizedBase[Length(NormalizedBase)] = '\' then
    Result := Copy(NormalizedDir, 1, Length(NormalizedBase)) = NormalizedBase
  else
    Result := Copy(NormalizedDir, 1, Length(NormalizedBase) + 1) = NormalizedBase + '\';
end;

function IsProtectedDir(const Dir: String): Boolean;
var
  ProtectedBases: array[0..4] of String;
  Index: Integer;
  Drive: String;
begin
  ProtectedBases[0] := ExpandConstant('{commonpf}');
  ProtectedBases[1] := ExpandConstant('{commonpf32}');
  ProtectedBases[2] := ExpandConstant('{commonpf64}');
  ProtectedBases[3] := ExpandConstant('{win}');
  ProtectedBases[4] := ExpandConstant('{sys}');
  for Index := 0 to 4 do
  begin
    if (ProtectedBases[Index] <> '') and DirIsWithin(Dir, ProtectedBases[Index]) then
    begin
      Result := True;
      Exit;
    end;
  end;
  Drive := ExtractFileDrive(Dir);
  if (Drive <> '') and (CompareText(NormalizeDir(Dir), Drive + '\') = 0) then
  begin
    Result := True;
    Exit;
  end;
  Result := False;
end;

function NextButtonClick(CurPageID: Integer): Boolean;
begin
  Result := True;
  if CurPageID = wpSelectDir then
  begin
    if IsProtectedDir(WizardForm.DirEdit.Text) then
    begin
      MsgBox('请选择当前用户可写的位置（例如 %LOCALAPPDATA%\Programs\ComicAtlas）。安装器不会请求管理员权限，也不能写入受保护的系统目录。', mbError, MB_OK);
      Result := False;
    end;
  end;
end;

function JsonEscape(const Value: String): String;
var
  Escaped: String;
begin
  Escaped := Value;
  StringChangeEx(Escaped, '\', '\\', True);
  StringChangeEx(Escaped, '"', '\"', True);
  Result := Escaped;
end;

procedure WriteInstallRecord;
var
  ConfigRoot, RecordPath, DataRoot, Content: String;
begin
  // 安装记录放在安装目录，记录安装版本、程序目录和安装时的默认数据根。
  // dataRoot 只是安装时的默认快照；用户修改数据根后以 config.json 为准。
  ConfigRoot := ExpandConstant('{app}');
  RecordPath := ConfigRoot + '\install.json';
  DataRoot := ExpandConstant('{app}\library');
  Content :=
    '{' + #13#10 +
    '  "version": "' + JsonEscape('{#Version}') + '",' + #13#10 +
    '  "installDir": "' + JsonEscape(ExpandConstant('{app}')) + '",' + #13#10 +
    '  "dataRoot": "' + JsonEscape(DataRoot) + '"' + #13#10 +
    '}' + #13#10;
  ForceDirectories(ConfigRoot);
  if not SaveStringToFile(RecordPath, Content, False) then
  begin
    // 记录写入失败不中止安装，只提示。
    MsgBox('无法写入安装记录：' + RecordPath + #13#10 +
      '安装已完成，但该记录可能缺失。', mbInformation, MB_OK);
  end;
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  TrayPath, ConfigPath: String;
  ResultCode: Integer;
begin
  if CurStep = ssPostInstall then
  begin
    WriteInstallRecord;
  end;

  if CurStep = ssInstall then
  begin
    TrayPath := ExpandConstant('{app}\comicatlas-tray.exe');
    ConfigPath := ExpandConstant('{app}\config.json');

    // 仅升级时处理旧托盘。全新安装或保留数据后重装时没有旧托盘，
    // 此时不停止、不快照、不中止，由新程序接管现有配置与数据。
    if FileExists(TrayPath) then
    begin
      // 升级前先停止已安装的旧托盘，避免覆盖正在运行的程序文件。
      Exec(TrayPath, '--stop', ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, ResultCode);

      // 旧托盘与配置都存在时，用旧托盘的 --backup-sqlite 生成一致快照；失败则中止安装。
      if FileExists(ConfigPath) then
      begin
        if (not Exec(TrayPath, '--backup-sqlite', ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, ResultCode)) or (ResultCode <> 0) then
        begin
          MsgBox('升级前的 SQLite 快照失败，安装已中止。数据没有被修改，请检查日志后重试。', mbError, MB_OK);
          Abort;
        end;
      end;
    end;
  end;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  DataRoot, TrayPath: String;
  ResultCode: Integer;
begin
  if CurUninstallStep = usUninstall then
  begin
    // 确保托盘已停止后再处理数据目录；[UninstallRun] 也会调用 --stop。
    TrayPath := ExpandConstant('{app}\comicatlas-tray.exe');
    if FileExists(TrayPath) then
    begin
      Exec(TrayPath, '--stop', ExpandConstant('{app}'), SW_HIDE, ewWaitUntilTerminated, ResultCode);
    end;

    DataRoot := ExpandConstant('{app}\library');
    if DirExists(DataRoot) then
    begin
      // 默认保留数据：按钮 1（是）表示保留，避免误删。
      if MsgBox('是否保留 ComicAtlas 数据？' + #13#10 + #13#10 +
        '默认保留，重新安装后可继续使用。' + #13#10 +
        '点击“是”保留数据；点击“否”删除数据。', mbConfirmation, MB_YESNO or MB_DEFBUTTON1) = IDNO then
      begin
        if MsgBox('删除后数据无法恢复，确认删除 ' + DataRoot + ' 吗？', mbConfirmation, MB_YESNO or MB_DEFBUTTON2) = IDYES then
        begin
          if not DelTree(DataRoot, True, True, True) then
          begin
            MsgBox('删除数据目录失败：' + DataRoot, mbError, MB_OK);
          end;
          DelTree(ExpandConstant('{app}\logs'), True, True, True);
          DelTree(ExpandConstant('{app}\runtime'), True, True, True);
          DeleteFile(ExpandConstant('{app}\config.json'));
          DeleteFile(ExpandConstant('{app}\install.json'));
        end;
      end;
    end;
  end;
end;
