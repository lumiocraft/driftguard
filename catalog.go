package main

// Setting is one registry value that Windows Update or an app commonly flips back.
type Setting struct {
	ID    string // stable short id used in profiles
	Group string
	Title string
	Key   string // full key path, hive first
	Name  string
	Want  uint32 // recommended REG_DWORD value
	Why   string
}

const (
	cdm    = `HKCU\Software\Microsoft\Windows\CurrentVersion\ContentDeliveryManager`
	adv    = `HKCU\Software\Microsoft\Windows\CurrentVersion\Explorer\Advanced`
	cloudM = `HKLM\SOFTWARE\Policies\Microsoft\Windows\CloudContent`
	sysPol = `HKLM\SOFTWARE\Policies\Microsoft\Windows\System`
)

var Catalog = []Setting{
	{"telemetry", "Privacy", "Diagnostic data level (0 = security only, honored fully on Enterprise, Basic on Home and Pro)", `HKLM\SOFTWARE\Policies\Microsoft\Windows\DataCollection`, "AllowTelemetry", 0, "Limits diagnostic data sent to Microsoft."},
	{"adid", "Privacy", "Advertising ID", `HKCU\Software\Microsoft\Windows\CurrentVersion\AdvertisingInfo`, "Enabled", 0, "Stops apps from using one ID to profile you across apps."},
	{"tailored", "Privacy", "Tailored experiences from diagnostic data", `HKCU\Software\Microsoft\Windows\CurrentVersion\Privacy`, "TailoredExperiencesWithDiagnosticDataEnabled", 0, "Stops personalised tips and ads based on diagnostic data."},
	{"typing", "Privacy", "Typing and inking personalisation collection", `HKCU\Software\Microsoft\InputPersonalization`, "RestrictImplicitTextCollection", 1, "Stops collecting typing and handwriting samples."},
	{"activityfeed", "Privacy", "Activity feed", sysPol, "EnableActivityFeed", 0, "Disables the Timeline-style activity feed."},
	{"activitypublish", "Privacy", "Publish user activities", sysPol, "PublishUserActivities", 0, "Stops publishing your activity history."},
	{"activityupload", "Privacy", "Upload user activities", sysPol, "UploadUserActivities", 0, "Stops syncing your activity history to the cloud."},
	{"consumer", "Bloat", "Consumer features (auto-installed promoted apps)", cloudM, "DisableWindowsConsumerFeatures", 1, "Stops Windows from silently installing promoted apps."},
	{"spotlight", "Bloat", "Windows Spotlight features", `HKCU\Software\Policies\Microsoft\Windows\CloudContent`, "DisableWindowsSpotlightFeatures", 1, "Removes Spotlight tips and ads."},
	{"startsuggest", "Bloat", "Suggested apps in Start", cdm, "SystemPaneSuggestionsEnabled", 0, "Hides app suggestions in Start."},
	{"silentapps", "Bloat", "Silent installs of suggested apps", cdm, "SilentInstalledAppsEnabled", 0, "Stops silent installs of suggested apps."},
	{"softlanding", "Bloat", "Welcome and tips experience", cdm, "SoftLandingEnabled", 0, "Stops tip notifications."},
	{"lockads", "Bloat", "Lock screen tips and ads", cdm, "RotatingLockScreenOverlayEnabled", 0, "Removes fun facts and ads on the lock screen."},
	{"cdm338388", "Bloat", "Suggested content slot 338388", cdm, "SubscribedContent-338388Enabled", 0, "Turns off a Settings and Start suggestion slot."},
	{"cdm338389", "Bloat", "Suggested content slot 338389", cdm, "SubscribedContent-338389Enabled", 0, "Turns off the Windows tips slot."},
	{"cdm310093", "Bloat", "Suggested content slot 310093", cdm, "SubscribedContent-310093Enabled", 0, "Turns off the welcome experience slot."},
	{"cdm353694", "Bloat", "Suggested content slot 353694", cdm, "SubscribedContent-353694Enabled", 0, "Turns off a Settings suggestion slot."},
	{"cdm353696", "Bloat", "Suggested content slot 353696", cdm, "SubscribedContent-353696Enabled", 0, "Turns off a Settings suggestion slot."},
	{"bingsearch", "Bloat", "Web results in Start search", `HKCU\Software\Policies\Microsoft\Windows\Explorer`, "DisableSearchBoxSuggestions", 1, "Keeps Start search local."},
	{"copilot", "AI", "Windows Copilot", `HKCU\Software\Policies\Microsoft\Windows\WindowsCopilot`, "TurnOffWindowsCopilot", 1, "Turns off the Copilot side panel policy."},
	{"recall", "AI", "Recall snapshots (AI data analysis)", `HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsAI`, "DisableAIDataAnalysis", 1, "Prevents Recall from saving screen snapshots."},
	{"widgets", "Bloat", "Widgets and news feed", `HKLM\SOFTWARE\Policies\Microsoft\Dsh`, "AllowNewsAndInterests", 0, "Disables the Widgets board."},
	{"fileext", "Usability", "Show file extensions", adv, "HideFileExt", 0, "Shows real file types, helps spot fake .pdf.exe files."},
	{"hidden", "Usability", "Show hidden files", adv, "Hidden", 1, "Shows hidden files and folders."},
	{"gamedvr", "Performance", "Game DVR background capture", `HKCU\System\GameConfigStore`, "GameDVR_Enabled", 0, "Stops background game recording overhead."},
	{"faststartup", "Performance", "Fast startup (hybrid shutdown)", `HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Power`, "HiberbootEnabled", 0, "Makes Shut down a real shutdown. Fixes many driver and update oddities."},
	{"noautoreboot", "Updates", "No automatic restart while signed in", `HKLM\SOFTWARE\Policies\Microsoft\Windows\WindowsUpdate\AU`, "NoAutoRebootWithLoggedOnUsers", 1, "Stops Windows Update from restarting while you work."},
	{"deliveryopt", "Updates", "Delivery Optimization peer uploads off", `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\DeliveryOptimization\Config`, "DODownloadMode", 0, "Stops uploading update files to other PCs."},
}

func ByID(id string) (Setting, bool) {
	for _, s := range Catalog {
		if s.ID == id {
			return s, true
		}
	}
	return Setting{}, false
}
