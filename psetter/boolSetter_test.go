package psetter_test

import (
	"testing"

	"github.com/nickwells/param.mod/v7/param"
	"github.com/nickwells/param.mod/v7/psetter"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestBoolSet(t *testing.T) {
	var b bool

	testCases := [...]struct {
		testhelper.ID
		testhelper.ExpErr
		ps     param.Setter
		expVal bool
	}{
		{
			ID:     testhelper.MkID("Bool"),
			ps:     psetter.Bool{Value: &b},
			expVal: true,
		},
		{
			ID: testhelper.MkID("Bool (inverted)"),
			ps: psetter.Bool{
				Value:  &b,
				Invert: true,
			},
			expVal: false,
		},
	}
	for _, tc := range testCases {
		b = !tc.expVal // force the value to != the expected value

		err := tc.ps.Set("dummy")
		testhelper.CheckExpErr(t, err, tc)

		if err == nil {
			testhelper.DiffBool(t, tc.IDStr(), "val", b, tc.expVal)
		}
	}
}

func TestBoolSetVal(t *testing.T) {
	var b bool

	testCases := []struct {
		testhelper.ID
		testhelper.ExpErr
		ps       param.Setter
		paramVal string
		expVal   bool
	}{
		{
			ID:       testhelper.MkID("good - set to true"),
			ps:       psetter.Bool{Value: &b},
			paramVal: "true",
			expVal:   true,
		},
		{
			ID:       testhelper.MkID("good - set to false"),
			ps:       psetter.Bool{Value: &b},
			paramVal: "false",
			expVal:   false,
		},
		{
			ID: testhelper.MkID("bad - invalid param"),
			ExpErr: testhelper.MkExpErr(
				"cannot interpret 'blah' as either true or false",
			),
			ps:       psetter.Bool{Value: &b},
			paramVal: "blah",
		},
		{
			ID: testhelper.MkID("good (inverted) - set to true"),
			ps: psetter.Bool{
				Value:  &b,
				Invert: true,
			},
			paramVal: "true",
			expVal:   false,
		},
		{
			ID: testhelper.MkID("good (inverted) - set to false"),
			ps: psetter.Bool{
				Value:  &b,
				Invert: true,
			},
			paramVal: "false",
			expVal:   true,
		},
		{
			ID: testhelper.MkID("bad (inverted) - invalid param"),
			ExpErr: testhelper.MkExpErr(
				"cannot interpret 'blah' as either true or false",
			),
			ps: psetter.Bool{
				Value:  &b,
				Invert: true,
			},
			paramVal: "blah",
		},
	}

	for _, tc := range testCases {
		b = !tc.expVal // force the value to != the expected value
		err := tc.ps.SetWithVal("dummy", tc.paramVal)

		testhelper.CheckExpErr(t, err, tc)

		if err != nil {
			testhelper.DiffBool(t, tc.IDStr(), "val (with err)", b, !tc.expVal)
		} else {
			testhelper.DiffBool(t, tc.IDStr(), "val", b, tc.expVal)
		}
	}
}
