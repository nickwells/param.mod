package param_test

import (
	"fmt"
	"testing"

	"github.com/nickwells/errutil.mod/errutil"
	"github.com/nickwells/param.mod/v7/param"
	"github.com/nickwells/param.mod/v7/paramset"
	"github.com/nickwells/param.mod/v7/psetter"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

const badParamErrorValue = "is invalid. It must start with a letter and" +
	" be followed by zero or more letters, digits or dashes"

func TestParamAdd(t *testing.T) {
	var p1 int64

	testCases := []struct {
		testhelper.ID
		testhelper.ExpPanic
		npi              *namedParamInitialiser
		paramShouldExist bool
	}{
		{
			ID:  testhelper.MkID("bad name - empty"),
			npi: &namedParamInitialiser{setter: psetter.Int[int64]{Value: &p1}},
			ExpPanic: testhelper.MkExpPanicError(
				"the parameter name",
				badParamErrorValue),
		},
		{
			ID: testhelper.MkID("bad name - bad char"),
			npi: &namedParamInitialiser{
				name:   "?",
				setter: psetter.Int[int64]{Value: &p1},
			},
			ExpPanic: testhelper.MkExpPanicError(
				"the parameter name",
				badParamErrorValue),
		},
		{
			ID: testhelper.MkID("bad name - bad first char"),
			npi: &namedParamInitialiser{
				name:   "-hello",
				setter: psetter.Int[int64]{Value: &p1},
			},
			ExpPanic: testhelper.MkExpPanicError(
				"the parameter name",
				badParamErrorValue),
		},
		{
			ID: testhelper.MkID("good name"),
			npi: &namedParamInitialiser{
				name:   "param-1",
				setter: psetter.Int[int64]{Value: &p1},
				opts: []param.ByNameOptFunc{
					param.AltNames("param-1-alt"),
					param.GroupName("test"),
				},
			},
			paramShouldExist: true,
		},
		{
			ID: testhelper.MkID("bad name - duplicate"),
			npi: &namedParamInitialiser{
				name:   "param-1",
				setter: psetter.Int[int64]{Value: &p1},
			},
			ExpPanic: testhelper.MkExpPanicError(
				"parameter name",
				"has already been used"),
			paramShouldExist: true,
		},
		{
			ID: testhelper.MkID("bad alt name - already used"),
			npi: &namedParamInitialiser{
				name:   "param-2",
				setter: psetter.Int[int64]{Value: &p1},
				opts:   []param.ByNameOptFunc{param.AltNames("param-1")},
			},
			ExpPanic: testhelper.MkExpPanicError(
				"parameter name",
				"has already been used"),
			paramShouldExist: true,
		},
		{
			ID: testhelper.MkID("bad alt name - invalid"),
			npi: &namedParamInitialiser{
				name:   "param-3",
				setter: psetter.Int[int64]{Value: &p1},
				opts:   []param.ByNameOptFunc{param.AltNames("?")},
			},
			ExpPanic: testhelper.MkExpPanicError(
				"parameter name",
				badParamErrorValue),
			paramShouldExist: true,
		},
		{
			ID: testhelper.MkID("bad alt name - already used as alt"),
			npi: &namedParamInitialiser{
				name:   "param-4",
				setter: psetter.Int[int64]{Value: &p1},
				opts:   []param.ByNameOptFunc{param.AltNames("param-1-alt")},
			},
			ExpPanic: testhelper.MkExpPanicError(
				"parameter name",
				`has already been used as an alternative to "param-1"`,
				`a member of parameter group "test"`),
			paramShouldExist: true,
		},
	}

	ps := paramset.NewNoHelpNoExitNoErrRpt()

	for _, tc := range testCases {
		var p *param.ByName

		pi := testhelper.PanicSafe(func() {
			if tc.npi != nil {
				npi := tc.npi

				p = ps.Add(npi.name, npi.setter, npi.desc, npi.opts...)
			}
		})
		testhelper.CheckExpPanic(t, pi, tc)

		p2, err := ps.GetParamByName(tc.npi.name)
		if tc.paramShouldExist {
			checkByNameVal(t, tc.IDStr(), tc.npi.name, p2, err, ShouldBeSet)
		} else {
			checkByNameVal(t, tc.IDStr(), tc.npi.name, p2, err, ShouldNotBeSet)
		}

		tc.npi.compare(t, tc.IDStr(), p, ShouldNotBeSet)
	}
}

// checkByNameVal checks the ByName value and the associated error
func checkByNameVal(t *testing.T, tcID, paramName string,
	p *param.ByName, err error,
	sbs ShouldBeSetType,
) {
	t.Helper()

	if sbs == ShouldBeSet {
		if p == nil {
			t.Log(tcID)
			t.Errorf("\t: the ByName param: %q should exist\n",
				paramName)
		}

		if err != nil {
			t.Log(tcID)
			t.Errorf("\t: error seen when getting the ByName param: %q: %v\n",
				paramName, err)
		}
	} else {
		if p != nil {
			t.Log(tcID)
			t.Errorf("\t: the ByName param: %q should not exist\n",
				paramName)
		}

		if err == nil {
			t.Log(tcID)
			t.Errorf("\t: no error seen when getting the ByName param: %q\n",
				paramName)
		}
	}
}

// checkByPosVal checks the ByPos value and the associated error
func checkByPosVal(t *testing.T, tcID string, paramIdx int,
	p *param.ByPos, err error,
	sbs ShouldBeSetType,
) {
	t.Helper()

	if sbs == ShouldBeSet {
		if p == nil {
			t.Log(tcID)
			t.Errorf("\t: the ByPos param: %d should exist\n",
				paramIdx)
		}

		if err != nil {
			t.Log(tcID)
			t.Errorf("\t: error seen when getting the ByPos param: %d: %v\n",
				paramIdx, err)
		}
	} else {
		if p != nil {
			t.Log(tcID)
			t.Errorf("\t: the ByPos param: %d should not exist\n",
				paramIdx)
		}

		if err == nil {
			t.Log(tcID)
			t.Errorf("\t: missing error when getting the ByPos param: %d\n",
				paramIdx)
		}
	}
}

func TestParamAddPos(t *testing.T) {
	var p1 int64

	testCases := []struct {
		testhelper.ID
		testhelper.ExpPanic
		pi []paramInitialisers

		paramsToParse          []string
		errsExpected           map[string][]string
		trailingParamsExpected []string
	}{
		{
			ID: testhelper.MkID("good params"),
			pi: []paramInitialisers{
				{
					npi: &namedParamInitialiser{
						name:   "param-1",
						setter: psetter.Int[int64]{Value: &p1},
						opts: []param.ByNameOptFunc{
							param.AltNames("param-1-alt"),
							param.GroupName("test"),
						},
					},
					npiSBS: ShouldBeSet,
				},
				{
					npi: &namedParamInitialiser{
						name:   "param-2",
						setter: psetter.Int[int64]{Value: &p1},
						opts: []param.ByNameOptFunc{
							param.AltNames("param-2-alt"),
							param.GroupName("test"),
						},
					},
					npiSBS: ShouldBeSet,
				},
				{
					ppi: &posParamInitialiser{
						name:   "ppi1",
						setter: psetter.Int[int64]{Value: &p1},
					},
					ppiSBS: ShouldBeSet,
				},
			},
			paramsToParse: []string{"1", "--", "extra1", "extra2"},
			errsExpected: map[string][]string{
				"": {
					`there were 2 unexpected extra parameters:` +
						` "extra1" "extra2"`,
				},
			},
			trailingParamsExpected: []string{"extra1", "extra2"},
		},
		{
			ID: testhelper.MkID("bad params - name empty"),
			pi: []paramInitialisers{
				{
					npi: &namedParamInitialiser{
						name:   "",
						setter: psetter.Int[int64]{Value: &p1},
						opts: []param.ByNameOptFunc{
							param.GroupName("test"),
						},
					},
				},
			},
			ExpPanic: testhelper.MkExpPanicError(
				"the parameter name",
				badParamErrorValue),
		},
		{
			ID: testhelper.MkID(
				"bad params - terminal ByPos and pre-existing ByName"),
			pi: []paramInitialisers{
				{
					npi: &namedParamInitialiser{
						name:   "param-1",
						setter: psetter.Int[int64]{Value: &p1},
						opts: []param.ByNameOptFunc{
							param.AltNames("param-1-alt"),
							param.GroupName("test"),
						},
					},
					npiSBS: ShouldBeSet,
				},
				{
					ppi: &posParamInitialiser{
						name:   "ppi1",
						setter: psetter.Int[int64]{Value: &p1},
						opts: []param.ByPosOptFunc{
							param.SetAsTerminal,
						},
					},
				},
			},
			ExpPanic: testhelper.MkExpPanicError(
				`can't add positional parameter 1: "ppi1":`,
				"the param set has 1 non-positional parameters.",
				" It cannot also have a terminal positional parameter as"+
					" the non-positional parameters will never be used."),
		},
		{
			ID: testhelper.MkID(
				"bad params - terminal ByPos and then add ByName"),
			pi: []paramInitialisers{
				{
					ppi: &posParamInitialiser{
						name:   "ppi1",
						setter: psetter.Int[int64]{Value: &p1},
						opts: []param.ByPosOptFunc{
							param.SetAsTerminal,
						},
					},
					ppiSBS: ShouldBeSet,
				},
				{
					npi: &namedParamInitialiser{
						name:   "param-1",
						setter: psetter.Int[int64]{Value: &p1},
						opts: []param.ByNameOptFunc{
							param.AltNames("param-1-alt"),
							param.GroupName("test"),
						},
					},
				},
			},
			ExpPanic: testhelper.MkExpPanicError(
				"it can never be used as the param set has" +
					" a terminal positional parameter"),
		},
		{
			ID: testhelper.MkID("bad params - terminal ByPos not the last"),
			pi: []paramInitialisers{
				{
					ppi: &posParamInitialiser{
						name:   "ppi1",
						setter: psetter.Int[int64]{Value: &p1},
						opts: []param.ByPosOptFunc{
							param.SetAsTerminal,
						},
					},
					ppiSBS: ShouldBeSet,
				},
				{
					ppi: &posParamInitialiser{
						name:   "ppi2",
						setter: psetter.Int[int64]{Value: &p1},
						opts:   []param.ByPosOptFunc{},
					},
				},
			},
			ExpPanic: testhelper.MkExpPanicError(
				`positional parameter 0 ("ppi1") is marked as terminal but` +
					" is not the last positional parameter"),
		},
		{
			ID: testhelper.MkID(
				"Parse(...) errors - ByPos: setter.Process(...) failure"),
			pi: []paramInitialisers{
				{
					ppi: &posParamInitialiser{
						name:   "ppi1",
						setter: &failingSetter{errMsg: "ByPos param"},
					},
					ppiSBS: ShouldBeSet,
				},
			},
			paramsToParse: []string{"1"},
			errsExpected: map[string][]string{
				"Positional parameter: 1 (ppi1)": {
					"failingSetter: ByPos param",
				},
			},
		},
		{
			ID: testhelper.MkID(
				"Parse(...) errors - ByName: setter.Process(...) failure"),
			pi: []paramInitialisers{
				{
					npi: &namedParamInitialiser{
						name:   "test99",
						setter: &failingSetter{errMsg: "ByName param"},
					},
					npiSBS: ShouldBeSet,
				},
			},
			paramsToParse: []string{"-test99", "val"},
			errsExpected: map[string][]string{
				"test99": {
					"failingSetter: ByName param",
				},
			},
		},
	}

	for _, tc := range testCases {
		ps := paramset.NewNoHelpNoExitNoErrRpt()

		var pi testhelper.PanicInfo

		var posIdx int

		for _, pInit := range tc.pi {
			if pInit.npi != nil {
				npi := pInit.npi
				pi = testhelper.PanicSafe(func() {
					ps.Add(npi.name, npi.setter, npi.desc, npi.opts...)
				})

				np, err := ps.GetParamByName(pInit.npi.name)
				checkByNameVal(t, tc.IDStr(), npi.name, np, err, pInit.npiSBS)

				if pi.Panicked {
					break
				}
			}

			if pInit.ppi != nil {
				ppi := pInit.ppi
				pi = testhelper.PanicSafe(func() {
					ps.AddByPos(ppi.name, ppi.setter, ppi.desc, ppi.opts...)
				})
				pp, err := ps.GetParamByPos(posIdx)
				checkByPosVal(t, tc.IDStr(), posIdx, pp, err, pInit.ppiSBS)

				if pi.Panicked {
					break
				}

				posIdx++
			}
		}

		testhelper.CheckExpPanic(t, pi, tc)

		if !pi.Panicked {
			pi := testhelper.PanicSafe(func() { ps.Parse(tc.paramsToParse) })
			if !testhelper.CheckNoPanic(t, tc.IDStr(), pi) {
				errMapCheck(t, tc.IDStr(), ps.Errors(), tc.errsExpected)

				testhelper.DiffSliceString(t,
					tc.IDStr(), "trailing parameters",
					ps.TrailingParams(), tc.trailingParamsExpected)
			}
		}
	}
}

// parsePSet will check that parsing hasn't happened yet and then parse the
// args with the pset and afterwards check that parsing has happened
func parsePSet(t *testing.T, ps *param.PSet, args []string) errutil.ErrMap {
	t.Helper()

	if err := ps.AlreadyParsed(); err != nil {
		t.Log(t.Name())
		t.Logf("\t: unexpected error: %s", err)
		t.Errorf("\t: PSet.AlreadyParsed() indicates parsing has been done")
	}

	pi := testhelper.PanicSafe(func() { ps.Parse(args) })
	if testhelper.CheckNoPanic(t, t.Name(), pi) {
		return ps.Errors()
	}

	if err := ps.AlreadyParsed(); err == nil {
		t.Log(t.Name())
		t.Errorf("\t: parsing complete but PSet.AlreadyParsed returns no error")
	}

	return ps.Errors()
}

func TestParamParseTwice(t *testing.T) {
	ps := paramset.NewNoHelpNoExitNoErrRpt()
	errMap := parsePSet(t, ps, []string{})

	if logErrMap(t, errMap) {
		t.Errorf("\t: unexpected errors were detected while parsing")
	}

	pi := testhelper.PanicSafe(func() { ps.Parse(nil) })
	testhelper.CheckExpPanicWithID(t, t.Name(), pi,
		testhelper.MkExpPanicError(
			"param.PSet.Parse has already been called, from:"))
}

func TestParamAddParamAfterParse(t *testing.T) {
	var p1 int64

	ps := paramset.NewNoHelpNoExitNoErrRpt()
	errMap := parsePSet(t, ps, nil)

	if logErrMap(t, errMap) {
		t.Errorf("\t: unexpected errors were detected while parsing")
	}

	pi := testhelper.PanicSafe(func() {
		ps.Add("testByName",
			psetter.Int[int64]{Value: &p1},
			"desc: this should not be added")
	})

	testhelper.CheckExpPanicWithID(t,
		"param.Add - adding a param after parsing",
		pi,
		testhelper.MkExpPanicError(
			`can't add named parameter: "testByName":`+
				" param.PSet.Parse has already been called, from:"))

	pi = testhelper.PanicSafe(func() {
		ps.AddByPos("testByPos",
			psetter.Int[int64]{Value: &p1},
			"desc: this should not be added")
	})

	testhelper.CheckExpPanicWithID(t,
		"param.AddByPos - adding a param after parsing",
		pi,
		testhelper.MkExpPanicError(
			`can't add positional parameter 1: "testByPos":`+
				" param.PSet.Parse has already been called, from:"))
}

func TestParamParse1(t *testing.T) {
	var p1 int64

	var p2 int64

	ps := paramset.NewNoHelpNoExitNoErrRpt()

	testCases := []struct {
		testhelper.ID
		name        string
		setter      psetter.Int[int64]
		desc        string
		expectedVal int64
	}{
		{
			ID:          testhelper.MkID("param1"),
			name:        "param1",
			setter:      psetter.Int[int64]{Value: &p1},
			desc:        "param 1",
			expectedVal: 99,
		},
		{
			ID:          testhelper.MkID("param2"),
			name:        "param2",
			setter:      psetter.Int[int64]{Value: &p2},
			desc:        "param 2",
			expectedVal: 0,
		},
	}

	for _, tc := range testCases {
		ps.Add(tc.name, tc.setter, tc.desc)
	}

	errMap := parsePSet(t, ps, []string{"-param1", "99"})

	if logErrMap(t, errMap) {
		t.Errorf("\t: unexpected errors were detected while parsing")
	}

	for _, tc := range testCases {
		if *tc.setter.Value != tc.expectedVal {
			t.Log(tc.IDStr())
			t.Errorf("\t: the value (= %d) was expected to be %d",
				*tc.setter.Value, tc.expectedVal)
		}
	}
}

func TestParamParse(t *testing.T) {
	var p1 int64

	testCases := []struct {
		testhelper.ID
		expectedEMap map[string][]string
		paramsPassed []string
		params       []*namedParamInitialiser
	}{
		{
			ID: testhelper.MkID(
				"one param, no error - separate param and value"),
			params: []*namedParamInitialiser{
				{
					name:   "test1",
					setter: psetter.Int[int64]{Value: &p1},
				},
			},
			paramsPassed: []string{
				"-test1", "99",
			},
		},
		{
			ID: testhelper.MkID("one param, no error - param=value"),
			params: []*namedParamInitialiser{
				{
					name:   "test1",
					setter: psetter.Int[int64]{Value: &p1},
				},
			},
			paramsPassed: []string{
				"-test1=99",
			},
		},
		{
			ID: testhelper.MkID("bad param, doesn't match"),
			params: []*namedParamInitialiser{
				{
					name:   "test1",
					setter: psetter.Int[int64]{Value: &p1},
				},
			},
			paramsPassed: []string{
				"-test2",
			},
			expectedEMap: map[string][]string{
				"test2": {"is not a parameter"},
			},
		},
		{
			ID: testhelper.MkID("bad param, no second part"),
			params: []*namedParamInitialiser{
				{
					name:   "test1",
					setter: psetter.Int[int64]{Value: &p1},
				},
			},
			paramsPassed: []string{
				"-test1",
			},
			expectedEMap: map[string][]string{
				"test1": {
					"a value must follow this parameter",
					"either following an '=' or as the next parameter",
				},
			},
		},
		{
			ID: testhelper.MkID("bad param, not a number"),
			params: []*namedParamInitialiser{
				{
					name:   "test1",
					setter: psetter.Int[int64]{Value: &p1},
				},
			},
			paramsPassed: []string{
				"-test1", "this is not a number",
			},
			expectedEMap: map[string][]string{
				"test1": {`could not interpret "this is not a number"` +
					` as a whole number`},
			},
		},
	}

	for _, tc := range testCases {
		ps := paramset.NewNoHelpNoExitNoErrRpt()

		for _, p := range tc.params {
			pi := testhelper.PanicSafe(func() {
				ps.Add(p.name, p.setter, p.desc, p.opts...)
			})

			if !testhelper.CheckNoPanic(t, tc.IDStr()+" adding: "+p.name, pi) {
				break
			}
		}

		pi := testhelper.PanicSafe(func() {
			ps.Parse(tc.paramsPassed)
		})
		if !testhelper.CheckNoPanic(t, tc.IDStr(), pi) {
			errMapCheck(t, tc.IDStr(), ps.Errors(), tc.expectedEMap)
		}
	}
}

func TestParamByName(t *testing.T) {
	var val1 int64 = 123

	val1InitialVal := fmt.Sprint(val1)
	ps := paramset.NewNoHelpNoExitNoErrRpt()

	const (
		param1Name    = "param1"
		param1AltName = "p1"
	)

	p := ps.Add(param1Name,
		psetter.Int[int64]{
			Value: &val1,
		},
		"an int64 parameter",
		param.AltNames(param1AltName))

	altNames := p.AltNames()
	if !testhelper.DiffInt(t, t.Name(), "parameter names", len(altNames), 2) {
		testhelper.DiffString(t, t.Name(), "principal name",
			altNames[0], param1Name)
		testhelper.DiffString(t, t.Name(), "alternative name",
			altNames[1], param1AltName)
	}

	ws := p.WhereSet()
	testhelper.DiffSliceString(t, t.Name(), "WhereSet", ws, []string{})

	testhelper.DiffString(t, t.Name(), "parameter initial value",
		p.InitialValue(), val1InitialVal)

	if pvr := p.Setter().ValueReq(); pvr != param.Mandatory {
		t.Error("a parameter value should be required for an int"+
			" ValueReq() returned: ", pvr.String())
	}

	if p.Setter().AllowedValues() == "" {
		t.Error(
			"a non-empty allowed values string is expected for an int")
	}
}
