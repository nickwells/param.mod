package psetter_test

import (
	"testing"
	"time"

	"github.com/nickwells/check.mod/v2/check"
	"github.com/nickwells/param.mod/v7/psetter"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestDuration(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		testhelper.ExpErr
		val         string
		expDuration time.Duration
		check       check.ValCk[time.Duration]
	}{
		{
			ID: testhelper.MkID("bad duration"),
			ExpErr: testhelper.MkExpErr(
				"could not parse \"blah\" as a duration"),
			val: "blah",
		},
		{
			ID:          testhelper.MkID("good duration - 1 hour"),
			val:         "1h",
			expDuration: time.Duration(1) * time.Hour,
		},
		{
			ID:     testhelper.MkID("bad duration - 1 hour LT check"),
			ExpErr: testhelper.MkExpErr("the value", "must be less than"),
			val:    "1h",
			check:  check.ValLT(time.Duration(1) * time.Hour),
		},
		{
			ID:          testhelper.MkID("good duration - 1 hour LT check"),
			val:         "1m",
			expDuration: time.Duration(1) * time.Minute,
			check:       check.ValLT(time.Duration(1) * time.Hour),
		},
		{
			ID:          testhelper.MkID("good duration - 2 hour GT check"),
			val:         "2h",
			expDuration: time.Duration(2) * time.Hour,
			check:       check.ValGT(time.Duration(1) * time.Hour),
		},
		{
			ID:     testhelper.MkID("bad duration - 1 hour GT check"),
			ExpErr: testhelper.MkExpErr("the value", "must be greater than"),
			val:    "1h",
			check:  check.ValGT(time.Duration(1) * time.Hour),
		},
	}

	for _, tc := range testCases {
		var d time.Duration

		ds := psetter.Duration{Value: &d}

		if tc.check != nil {
			ds.Checks = []check.Duration{tc.check}
		}

		err := ds.SetWithVal("", tc.val)

		ok := testhelper.CheckExpErr(t, err, tc)
		if ok && err == nil {
			testhelper.DiffDuration(t, tc.IDStr(), "val", d, tc.expDuration)
		}
	}
}
