; ITER | Copyright (c) 2026 Yannie D. Forest. All rights reserved. NO LICENCE IS GRANTED. See LICENCE.txt.
;
; Iter's installer for Windows, made by Inno Setup on GitHub's Windows machine (.github/workflows/windows.yml).
; It needs an administrator's yes, once: the part that owns the tunnel is a service of the computer. It follows Windows' own Day or
; Night, speaks the eight languages (words.iss is written by windows/build.py from src/words), and puts everything in Program Files,
; where only an administrator may change it.

#ifndef Programs
  #define Programs "..\out"
#endif
#ifndef OutputDir
  #define OutputDir "..\out\installer"
#endif
#include AddBackslash(Programs) + "words.iss"

[Setup]
AppId={{6D0B2A0E-3C57-4E0B-8D0C-2F1A9B7E5C14}
AppName=Iter
AppVersion={#Version}
AppVerName=Iter {#Version}
AppPublisher=Yannie D. Forest
AppCopyright=Copyright (c) 2026 Yannie D. Forest. All rights reserved.
VersionInfoVersion={#Four}
VersionInfoProductVersion={#Four}
VersionInfoDescription=Iter installer
VersionInfoProductName=Iter
DefaultDirName={autopf}\Iter
UsePreviousAppDir=no
DisableDirPage=yes
DisableProgramGroupPage=yes
DisableReadyPage=yes
PrivilegesRequired=admin
MinVersion=10.0.17763
ArchitecturesAllowed=x64os
ArchitecturesInstallIn64BitMode=x64os
OutputDir={#OutputDir}
OutputBaseFilename=Iter-Windows-Setup
Compression=lzma2/max
SolidCompression=yes
CloseApplications=yes
RestartApplications=no
SetupIconFile=..\..\assets\icons\windows\iter.ico
UninstallDisplayIcon={app}\Iter.exe
UninstallDisplayName=Iter
ShowLanguageDialog=yes
WizardStyle=modern dynamic windows11 excludelightcontrols hidebevels
WizardBackColor=#f2f1fb
WizardBackColorDynamicDark=#11101b
WizardImageFile=..\..\assets\icons\windows\setup-side-day.png
WizardImageFileDynamicDark=..\..\assets\icons\windows\setup-side-night.png
WizardImageBackColor=none
WizardImageBackColorDynamicDark=none
WizardSmallImageFile=..\..\assets\icons\windows\setup-corner-day.png
WizardSmallImageFileDynamicDark=..\..\assets\icons\windows\setup-corner-night.png
WizardSmallImageBackColor=none
WizardSmallImageBackColorDynamicDark=none

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "fr"; MessagesFile: "compiler:Languages\French.isl"
Name: "ht"; MessagesFile: "compiler:Default.isl,Kreyol.isl"
Name: "es"; MessagesFile: "compiler:Languages\Spanish.isl"
Name: "pt"; MessagesFile: "compiler:Languages\BrazilianPortuguese.isl"
Name: "it"; MessagesFile: "compiler:Languages\Italian.isl"
Name: "nl"; MessagesFile: "compiler:Languages\Dutch.isl"
Name: "de"; MessagesFile: "compiler:Languages\German.isl"

[Tasks]
Name: "desktop"; Description: "{cm:ins_desktop}"

[Files]
Source: "{#Programs}\Iter.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Programs}\IterTunnel.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Programs}\wireguard.dll"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#Programs}\wireguard-licence.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\LICENCE.txt"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\..\THIRD_PARTY_NOTICES.txt"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\Iter"; Filename: "{app}\Iter.exe"
Name: "{autodesktop}\Iter"; Filename: "{app}\Iter.exe"; Tasks: desktop

[Registry]
; the language chosen here is the one Iter opens in, until another is chosen in Iter
Root: HKLM; Subkey: "Software\Iter"; ValueType: string; ValueName: "lang"; ValueData: "{language}"; Flags: uninsdeletekey
; a link of another app may ask Iter for a country (iter:FR): Iter shows it, and connects only when a person presses
Root: HKLM; Subkey: "Software\Classes\iter"; ValueType: string; ValueData: "URL:Iter"; Flags: uninsdeletekey
Root: HKLM; Subkey: "Software\Classes\iter"; ValueType: string; ValueName: "URL Protocol"; ValueData: ""
Root: HKLM; Subkey: "Software\Classes\iter\DefaultIcon"; ValueType: string; ValueData: "{app}\Iter.exe,0"
Root: HKLM; Subkey: "Software\Classes\iter\shell\open\command"; ValueType: string; ValueData: """{app}\Iter.exe"" ""%1"""

[Run]
Filename: "{app}\Iter.exe"; Description: "{cm:ins_open}"; Flags: nowait postinstall skipifsilent runasoriginaluser

[UninstallRun]
Filename: "{app}\Iter.exe"; Parameters: "/leave"; RunOnceId: "Leave"; Flags: runhidden
Filename: "{sys}\taskkill.exe"; Parameters: "/f /im Iter.exe"; RunOnceId: "End"; Flags: runhidden
Filename: "{app}\IterTunnel.exe"; Parameters: "/uninstall"; RunOnceId: "Tunnel"; Flags: runhidden

[UninstallDelete]
Type: filesandordirs; Name: "{app}\Data"
Type: dirifempty; Name: "{app}"

[Code]
var
  Web: TOutputMsgWizardPage;

{ Microsoft's own test for WebView2: a version under one of these keys. }
function HasWeb: Boolean;
var
  V: String;
begin
  Result := (RegQueryStringValue(HKLM32, 'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}', 'pv', V) and (V <> '') and (V <> '0.0.0.0'))
    or (RegQueryStringValue(HKCU, 'Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}', 'pv', V) and (V <> '') and (V <> '0.0.0.0'));
end;

procedure OpenWeb(Sender: TObject);
var
  Code: Integer;
begin
  ShellExecAsOriginalUser('open', 'https://developer.microsoft.com/microsoft-edge/webview2/consumer/', '', '', SW_SHOWNORMAL, ewNoWait, Code);
end;

procedure InitializeWizard;
var
  Key: TNewButton;
begin
  Web := CreateOutputMsgPage(wpWelcome, 'Microsoft Edge WebView2', CustomMessage('ins_web_h'), CustomMessage('ins_web_p'));
  Key := TNewButton.Create(Web);
  Key.Caption := CustomMessage('ins_web_key');
  Key.Width := ScaleX(230);
  Key.Height := ScaleY(27);
  Key.Top := Web.MsgLabel.Top + Web.MsgLabel.Height + ScaleY(14);
  Key.OnClick := @OpenWeb;
  Key.Parent := Web.Surface;
end;

function ShouldSkipPage(PageID: Integer): Boolean;
begin
  Result := (PageID = Web.ID) and HasWeb;
end;

procedure CurPageChanged(CurPageID: Integer);
begin
  if CurPageID = wpSelectTasks then
    WizardForm.NextButton.Caption := SetupMessage(msgButtonInstall);
end;

{ Is a tunnel open now? Then the person is asked first: closing it lets the internet out. }
function MayClose: Boolean;
var
  Code: Integer;
  Exe: String;
begin
  Result := True;
  Exe := ExpandConstant('{app}\IterTunnel.exe');
  if FileExists(Exe) and Exec(Exe, '/running', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0) then
    Result := SuppressibleMsgBox(CustomMessage('ins_on'), mbConfirmation, MB_YESNO, IDYES) = IDYES;
end;

function NextButtonClick(CurPageID: Integer): Boolean;
begin
  Result := (CurPageID <> wpSelectTasks) or MayClose;
end;

function InitializeUninstall: Boolean;
begin
  Result := MayClose;
end;

{ Before any file is changed: the window of an older Iter ends, its tunnel closes, and its services stop. }
function PrepareToInstall(var NeedsRestart: Boolean): String;
var
  Code: Integer;
  App: String;
begin
  Result := '';
  App := ExpandConstant('{app}');
  if FileExists(App + '\Iter.exe') then
  begin
    Exec(App + '\Iter.exe', '/leave', '', SW_HIDE, ewWaitUntilTerminated, Code);
    Exec(ExpandConstant('{sys}\taskkill.exe'), '/f /im Iter.exe', '', SW_HIDE, ewWaitUntilTerminated, Code);
  end;
  if FileExists(App + '\IterTunnel.exe') then
    Exec(App + '\IterTunnel.exe', '/stop', '', SW_HIDE, ewWaitUntilTerminated, Code);
end;

procedure CurStepChanged(CurStep: TSetupStep);
var
  Code: Integer;
begin
  if CurStep = ssPostInstall then
  begin
    WizardForm.StatusLabel.Caption := CustomMessage('ins_tunnel');
    if not Exec(ExpandConstant('{app}\IterTunnel.exe'), '/install ' + ActiveLanguage, '', SW_HIDE, ewWaitUntilTerminated, Code) or (Code <> 0) then
    begin
      Log('The service could not be put in place: ' + IntToStr(Code));
      SuppressibleMsgBox(CustomMessage('ins_fail'), mbError, MB_OK, IDOK);
    end;
  end;
end;
