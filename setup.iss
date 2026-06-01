[Setup]
AppName=Flutter Scaffolder (fs-tool)
AppVersion=1.0.0
AppPublisher=fs-tool
DefaultDirName={localappdata}\fs-tool
DefaultGroupName=Flutter Scaffolder
UninstallDisplayIcon={app}\fs.exe
Compression=lzma2
SolidCompression=yes
OutputDir=.
OutputBaseFilename=fs-tool-setup
PrivilegesRequired=lowest
DisableProgramGroupPage=yes
DisableReadyPage=yes
DisableFinishedPage=no
WizardStyle=modern

[Languages]
Name: "english"; MessagesFile: "compiler:Default.isl"

[Files]
Source: "fs.exe"; DestDir: "{app}"; Flags: ignoreversion

[Registry]
Root: HKCU; Subkey: "Environment"; ValueType: expandsz; ValueName: "Path"; \
    ValueData: "{olddata};{app}"; Check: NeedsAddPath('{app}')

[UninstallRun]
Filename: "{cmd}"; Parameters: "/c echo." ; Flags: runhidden

[UninstallDelete]
Type: files; Name: "{app}\fs.exe"
Type: dirifempty; Name: "{app}"

[Code]

function NeedsAddPath(Param: string): boolean;
var
  OrigPath: string;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER,
    'Environment', 'Path', OrigPath) then
  begin
    Result := True;
    exit;
  end;
  Result := Pos(Lowercase(Param), Lowercase(OrigPath)) = 0;
end;

procedure CurStepChanged(CurStep: TSetupStep);
begin
  if CurStep = ssPostInstall then
  begin
    MsgBox('fs-tool installed successfully!' + #13#10 + #13#10 +
      'Run from any terminal:' + #13#10 +
      '  fs my_project    (new project)' + #13#10 +
      '  fs .             (existing project)' + #13#10 + #13#10 +
      'Restart your terminal or refresh PATH to use it.',
      mbInformation, MB_OK);
  end;
end;
