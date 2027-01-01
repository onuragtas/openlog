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
	CheckOpenServices  = "open_services"
	CheckContainers    = "containers"
	CheckAccounts      = "accounts"
	CheckPreload       = "preload"
	CheckHardening     = "hardening"
	CheckGuarded       = "guarded"
)

// Checks lists them.
var Checks = []string{CheckDatabases, CheckSSH, CheckSudo, CheckSecrets, CheckPackages, CheckKernel, CheckContainerCode, CheckWebshells, CheckBackups, CheckServices,
	CheckReboot, CheckDecoys, CheckOpenServices, CheckContainers, CheckAccounts, CheckPreload, CheckHardening, CheckGuarded}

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

	// StateDatabaseReachable: other machines can reach it, and it asks for a password.
	StateDatabaseReachable = "database_reachable"
	// StateServiceControl: a service gives anybody who can reach it control of the host or its secrets. StateServiceOpen: it tells them about it.
	StateServiceControl = "service_control"
	StateServiceOpen    = "service_open"
	// StateContainerEscape: who breaks into the container has the host. Reason says why, as one of the Escape words.
	StateContainerEscape = "container_escape"
	// StateContainerWide: the container shares a part of the host with less than that.
	StateContainerWide     = "container_wide"
	StateAccountRoot       = "account_uid0"
	StateAccountNoPassword = "account_no_password"
	StatePreloadFile       = "preload_file"
	StatePAMExec           = "pam_exec"
	StatePreloadEnv        = "preload_env"
	StateBackupLocal       = "backup_local_only"
	// StateHardening is one item for the whole host; Posture.Controls says which.
	StateHardening = "hardening"
)

// CheckLogs is the check of notices about logs. It has no result of its own.
const CheckLogs = "logs"

// States of a Notice.
const (
	StateGuardedRead  = "guarded_read"
	StateLogShrunk    = "log_shrunk"
	StateModuleLoaded = "module_loaded"
)

// KindNotice is something that happened and that the sensor itself could judge. Nothing makes it undone.
const KindNotice = "notice"

// Notice is such an event.
type Notice struct {
	Check  string `json:"check"`
	State  string `json:"state"`
	Object string `json:"object"`
	Reason string `json:"reason,omitempty"`
	Detail string `json:"detail,omitempty"`
}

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
	// Controls are the settings CheckHardening compared, passed ones included.
	Controls []HardeningControl `json:"controls,omitempty"`
}

// HardeningControl is one setting. The server has the texts.
type HardeningControl struct {
	ID string `json:"id"`
	OK bool   `json:"ok"`
	// Value is what was found, such as "0" or "mode 644".
	Value string `json:"value,omitempty"`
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

// HardeningControls are the ids of the settings CheckHardening compares. The server has words for each (internal/security/hardening.go).
var HardeningControls = []string{"firewall", "automatic_updates", "mandatory_access", "perm_shadow", "perm_gshadow", "perm_passwd", "perm_group", "perm_sudoers", "perm_sshd", "perm_cron", "ssh_empty_password", "ssh_host_based", "ssh_user_environment", "ssh_forwarding", "aslr", "ptrace", "bpf", "protected_links", "suid_dump", "kernel_addresses", "kernel_log", "source_route", "redirects", "syn_cookies", "time", "logs_kept", "docker_privileges", "docker_network", "docker_users"}
