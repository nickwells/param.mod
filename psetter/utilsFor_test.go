package psetter_test

import (
	"fmt"

	"github.com/nickwells/errutil.mod/errutil"
)

// logErrs will report the errors (if any) to stdout
func logErrs(errMap errutil.ErrMap) {
	for k, errs := range errMap {
		fmt.Println("Errors for:", k)

		for _, err := range errs {
			fmt.Println("\t:", err)
		}
	}
}
