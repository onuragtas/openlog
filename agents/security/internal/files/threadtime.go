package files

import "time"

// ThreadTime is the CPU time the calling thread has used, for work that is paid for in it. The caller has locked itself to its thread.
func ThreadTime() time.Duration { return threadTime() }
