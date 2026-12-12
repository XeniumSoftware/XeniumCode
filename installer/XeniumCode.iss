#ifndef AppVersion
  #define AppVersion "0.1.0"
#endif

[Setup]
AppId={{C3F7A1D8-8421-4EE6-A7B1-627B9B11B991}
AppName=Xenium Code
AppVersion={#AppVersion}
AppPublisher=XeniumSoftware
DefaultDirName={userappdata}\Programs\XeniumCode
DefaultGroupName=Xenium Code
PrivilegesRequired=lowest
OutputDir=..\dist
OutputBaseFilename=XeniumCode-Setup
Compression=lzma
SolidCompression=yes
WizardStyle=modern
UninstallDisplayName=Xenium Code

[Files]
Source: "..\dist\XeniumCode.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\dist\xenium.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{group}\Xenium Code"; Filename: "{app}\XeniumCode.exe"

[Registry]
Root: HKCU; Subkey: "Environment"; ValueType: string; ValueName: "Path"; ValueData: "{olddata};{app}"; Flags: preservestringtype; Check: NeedsAddPath(ExpandConstant("{app}"))

[Code]
function NeedsAddPath(Param: string): Boolean;
var
  ExistingPath: string;
begin
  if not RegQueryStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', ExistingPath) then
    ExistingPath := '';
  Result := Pos(';' + Uppercase(Param) + ';', ';' + Uppercase(ExistingPath) + ';') = 0;
end;

procedure CurUninstallStepChanged(CurUninstallStep: TUninstallStep);
var
  ExistingPath: string;
  Entries: TStringList;
  NewPath: string;
  I: Integer;
begin
  if CurUninstallStep = usUninstall then
  begin
    if RegQueryStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', ExistingPath) then
    begin
      Entries := TStringList.Create;
      try
        Entries.StrictDelimiter := True;
        Entries.Delimiter := ';';
        Entries.DelimitedText := ExistingPath;
        NewPath := '';
        for I := 0 to Entries.Count - 1 do
          if CompareText(Trim(Entries[I]), ExpandConstant('{app}')) <> 0 then
          begin
            if NewPath <> '' then NewPath := NewPath + ';';
            NewPath := NewPath + Entries[I];
          end;
        RegWriteStringValue(HKEY_CURRENT_USER, 'Environment', 'Path', NewPath);
      finally
        Entries.Free;
      end;
    end;
  end;
end;
