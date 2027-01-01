package sensorevent

// What is unsafe about the host as it is now, and not what happened on it (docs/contracts/security-sensor.md §10). A server that does not know these kinds keeps
// the events and makes nothing of them.
const (
	// KindPosture is the result of one check of the host's configuration.
	KindPosture = "posture"
	// KindDecoy says that somebody opened a file nobody has a reason to open.
	KindDecoy = "decoy"
)

// Checks, in the order they are shown.
const (
	CheckDatabases     = "databases"
	CheckSSH           = "ssh"
	CheckSudo          = "sudo"
	CheckSecrets       = "secrets"
	CheckPackages      = "packages"
	CheckKernel        = "kernel"
	CheckContainerCode = "container_code"
	CheckWebshells     = "webshells"
	CheckBackups       = "backups"
	CheckServices      = "services"
	CheckReboot        = "reboot"
	CheckDecoys        = "decoys"
)

// Checks lists them.
var Checks = []string{CheckDatabases, CheckSSH, CheckSudo, CheckSecrets, CheckPackages, CheckKernel, CheckContainerCode, CheckWebshells, CheckBackups, CheckServices,
	CheckReboot, CheckDecoys}

// States an item can report.
const (
	StateDatabaseExposed = "database_exposed"
	StateSSHRootLogin    = "ssh_root_login"
	StateSSHPassword     = "ssh_password"
	// StateSSHPartly: root or passwords are let in by a Match block, so only for some connections.
	StateSSHPartly         = "ssh_partly"
	StateSudoNoPassword    = "sudo_no_password"
	StateSecretInArguments = "secret_in_arguments"
	StatePackageFile       = "package_file_modified"
	StatePAMUnowned        = "pam_module_unowned"
	StateKernelModule      = "kernel_module"
	StateKernelHidden      = "kernel_taint_unexplained"
	StateContainerCode     = "container_code"
	StateWebshell          = "webshell"
	StateBackupFailed      = "backup_failed"
	StateBackupStale       = "backup_stale"
	StateBackupReadable    = "backup_readable"
	StateBackupMissing     = "backup_missing"
	StateServiceRestarts   = "service_restarts"
	StateRebootPending     = "reboot_pending"
	StateDecoyMissing      = "decoy_missing"
	// StateDecoyRead is made by the server from a KindDecoy event.
	StateDecoyRead = "decoy_read"
)

// Limits of one result.
const (
	MaxPostureItems = 200
	MaxPostureNotes = 20
)

// Posture is what one check found. Items is everything that is wrong now.
type Posture struct {
	Check string `json:"check"`
	// Complete: everything was looked at, so what is not in Items is not, or no longer, wrong. Error says why it was not; nothing is then known to be fixed.
	Complete bool   `json:"complete"`
	Error    string `json:"error,omitempty"`
	// Notes are for people: what was seen and is not reported, and what could not be judged.
	Notes []string      `json:"notes,omitempty"`
	Items []PostureItem `json:"items,omitempty"`
}

// PostureItem is one thing that is wrong. State, Object and Reason identify it and hold nothing that changes while it stays wrong.
type PostureItem struct {
	State  string `json:"state"`
	Object string `json:"object"`
	Reason string `json:"reason,omitempty"`
	// Detail is the evidence. It never holds a secret or a line of a configuration file that may have one.
	Detail string `json:"detail,omitempty"`
}

// Decoy is an access to a decoy file.
type Decoy struct {
	Path string `json:"path"`
	// Programs are command lines, masked, that were started just before and name the file. The kernel does not say who opened it.
	Programs []string `json:"programs,omitempty"`
	Count    uint32   `json:"count"`
}
