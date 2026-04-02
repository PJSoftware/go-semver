package semver

import (
	"fmt"
	"strconv"
)

// atoi() simplifies the call to `strconv.atoi()` by handling the error
// condition internally. The code calling atoi() must insure that only a numeric
// string is passed to it.
func atoi(a string) int {
	i, err := strconv.Atoi(a)
	if err != nil {
		panic(fmt.Sprintf("error in atoi: %s", err))
	}
	return i
}
