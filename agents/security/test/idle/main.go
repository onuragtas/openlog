// Command idle does nothing for as long as it is told to run: the program of a service in test/run.sh programs. What distributions call sleep is
// sometimes a script or a part of a larger program.
package main

import "time"

func main() {
	for {
		time.Sleep(time.Hour)
	}
}
