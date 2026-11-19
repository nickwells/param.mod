package param_test

import (
	"testing"

	"github.com/nickwells/param.mod/v7/param"
	"github.com/nickwells/param.mod/v7/paramset"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

type pfxFunc struct {
	pfx string
	f   func(*param.PSet, string)
}

func TestSetEnv(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		testhelper.ExpPanic
		seq []pfxFunc
	}{
		{
			ID: testhelper.MkID("empty set - SetEnvPrefix - empty prefix"),
			ExpPanic: testhelper.MkExpPanic(
				`environment variable prefix must not be empty`),
			seq: []pfxFunc{
				{
					pfx: "",
					f:   (*param.PSet).SetEnvPrefix,
				},
			},
		},
		{
			ID: testhelper.MkID("empty set - AddEnvPrefix - empty prefix"),
			ExpPanic: testhelper.MkExpPanic(
				`environment variable prefix must not be empty`),
			seq: []pfxFunc{
				{
					pfx: "",
					f:   (*param.PSet).AddEnvPrefix,
				},
			},
		},
		{
			ID: testhelper.MkID("one prefix - AddEnvPrefix - empty prefix"),
			ExpPanic: testhelper.MkExpPanic(
				`environment variable prefix must not be empty`),
			seq: []pfxFunc{
				{
					pfx: "somePfx_",
					f:   (*param.PSet).SetEnvPrefix,
				},
				{
					pfx: "",
					f:   (*param.PSet).AddEnvPrefix,
				},
			},
		},
		{
			ID: testhelper.MkID("empty set - SetEnvPrefix - good prefix"),
			seq: []pfxFunc{
				{
					pfx: "somePfx_",
					f:   (*param.PSet).SetEnvPrefix,
				},
			},
		},
		{
			ID: testhelper.MkID("one prefix - AddEnvPrefix - good prefix"),
			seq: []pfxFunc{
				{
					pfx: "somePfx_",
					f:   (*param.PSet).SetEnvPrefix,
				},
				{
					pfx: "another_good_prefix_",
					f:   (*param.PSet).AddEnvPrefix,
				},
			},
		},
		{
			ID: testhelper.MkID("one prefix - AddEnvPrefix - bad prefix"),
			ExpPanic: testhelper.MkExpPanic(
				`invalid environment variable prefix: "some_": ` +
					`it's a prefix of the already added: "some_Pfx_"`,
			),
			seq: []pfxFunc{
				{
					pfx: "some_Pfx_",
					f:   (*param.PSet).SetEnvPrefix,
				},
				{
					pfx: "some_",
					f:   (*param.PSet).AddEnvPrefix,
				},
			},
		},
		{
			ID: testhelper.MkID("one prefix - AddEnvPrefix - bad prefix"),
			ExpPanic: testhelper.MkExpPanic(
				`invalid environment variable prefix: "some_Pfx_": ` +
					`the already added: "some_" is a prefix of it`,
			),
			seq: []pfxFunc{
				{
					pfx: "some_",
					f:   (*param.PSet).SetEnvPrefix,
				},
				{
					pfx: "some_Pfx_",
					f:   (*param.PSet).AddEnvPrefix,
				},
			},
		},
	}
	for _, tc := range testCases {
		ps := paramset.NewNoHelpNoExitNoErrRpt()

		panicked, panicVal, stack := testhelper.PanicSafe(func() {
			for _, pf := range tc.seq {
				pf.f(ps, pf.pfx)
			}
		})

		testhelper.CheckExpPanicError(t, panicked, panicVal, tc, stack)
	}
}
