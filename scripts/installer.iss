; Inno Setup script for Anhe Player (Windows x64)
; Build with: iscc scripts\installer.iss

#define MyAppName "Anhe Player"
#define MyAppVersion "0.1.0"
#define MyAppExeName "anhe.exe"

[Setup]
AppId={{8D43B8D1-4D87-4F2B-9A4C-2B8F8E7F0A11}
AppName={#MyAppName}
AppVersion={#MyAppVersion}
DefaultDirName={localappdata}\Programs\{#MyAppName}
DefaultGroupName={#MyAppName}
PrivilegesRequired=lowest
OutputDir=..\dist
OutputBaseFilename=AnhePlayer-Setup-{#MyAppVersion}-x64
SetupIconFile=..\assets\icon.ico
Compression=lzma2
SolidCompression=yes
WizardStyle=modern

[Tasks]
Name: "desktopicon"; Description: "Create a &desktop shortcut"; GroupDescription: "Additional icons:"; Flags: unchecked
Name: "fileassoc"; Description: "Register media file associations (.mp4, .mkv, .mov, etc.)"; GroupDescription: "System integration:"

[Files]
Source: "..\anhe.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\assets\icon.ico"; DestDir: "{app}\assets"; Flags: ignoreversion
Source: "..\scripts\register_file_assoc.ps1"; DestDir: "{app}\scripts"; Flags: ignoreversion

[Icons]
Name: "{group}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\assets\icon.ico"
Name: "{autodesktop}\{#MyAppName}"; Filename: "{app}\{#MyAppExeName}"; IconFilename: "{app}\assets\icon.ico"; Tasks: desktopicon

[Run]
Filename: "powershell.exe"; Parameters: "-NoProfile -ExecutionPolicy Bypass -File ""{app}\scripts\register_file_assoc.ps1"" -ExePath ""{app}\{#MyAppExeName}"" -IconPath ""{app}\assets\icon.ico"""; Flags: runhidden; Tasks: fileassoc
Filename: "{app}\{#MyAppExeName}"; Description: "Launch {#MyAppName}"; Flags: nowait postinstall skipifsilent
