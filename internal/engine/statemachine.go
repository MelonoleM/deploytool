package engine

type ServiceState string

const (
	NotInstalled ServiceState = "NotInstalled"
	Installing   ServiceState = "Installing"
	Installed    ServiceState = "Installed"
	Running      ServiceState = "Running"
	Stopped      ServiceState = "Stopped"
	Failed       ServiceState = "Failed"
	StartFailed  ServiceState = "StartFailed"
	Skipped      ServiceState = "Skipped"
	Updating     ServiceState = "Updating"
	Uninstalling ServiceState = "Uninstalling"
)
