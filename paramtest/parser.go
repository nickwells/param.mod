package paramtest

import (
	"errors"
	"testing"

	"github.com/nickwells/errutil.mod/errutil"
	"github.com/nickwells/param.mod/v7/param"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

// Parser holds the values needed to test that the parameters given in a PSet
// correctly fill in the expected values in a interface when a given set of
// arguments is passed.
//
// When creating multiple Parsers you should give each instance a new PSet as
// the PSet remembers whether Parse has previously been called and will panic
// if called twice.
//
// If the CmpFunc returns a non-nil error the test is taken to have
// failed. The CmpFunc will be passed the Val and ExpVal values and should
// check that the contents of Val after parsing the Args matches the
// ExpVal. You might find the testhelper.DiffAnyVal func to be of help with
// this.
//
// You should construct the PSet, adding params that set values in Val so
// that when the supplied Args are Parsed they will update that value ready
// for it to be compared with ExpVal.
//
// When constructing the PSet you should use the NewNoHelpNoExitNoErrRpt()
// func from the paramset package so as not to have any interference in the
// test from the standard help parameters. Note that this will mean that any
// errors due to parameters whose names clash with standard parameters will
// not be caught but this test can be performed separately.
//
// If you need to perform some setup before running the test or cleanup
// afterwards you should set the Pre and Post runctions accordingly. If
// either is nil then it is not run. Any errors returned by these functions
// conmstitute a test failure and will be reported as such.
type Parser struct {
	// ID identifies the test.
	testhelper.ID

	// ExpParseErrors is the collection of errors expected after PSet.Parse
	// (and the PostParse func , if any) is called.
	ExpParseErrors errutil.ErrMap
	// Ps is thePSet which will have Parse called on it.
	Ps *param.PSet

	// Val is the value to be populated by Parse.
	Val any
	// ExpVal is the value that Val is expected to have after PSet.Parse (and
	// the PostParse func , if any) is called.
	ExpVal any
	// CheckFunc should return an error if Val differs unexpectedly from
	// ExpVal. If it is nil then the value check is skipped; the user can
	// choose to test the Parse.Val against the Parser.ExpVal directly
	CheckFunc func(val, expVal any) error

	// Pre, if not nil, is called before Parse. Any error will stop the Test
	// and the error will be returned.
	Pre func() error
	// PostParse, if not nil, is called after Parse and before any errors are
	// gathered and checked and before the values are compared. Any error
	// will stop the Test and the error will be returned.
	PostParse func(*param.PSet, any) error
	// Post, if not nil, is called at the very end. Any error will be
	// returned.
	Post func() error

	// Args are the parameters to be passed to PSet.Parse.
	Args []string
}

// Test perfoms the test - it will call Parse on the PSet, passing the
// Args. It will check that the mapped errors match the ErrMap returned by
// Parse and then will call CmpFunc reporting any error that returns as a
// test error. It will return a non-nil error if the test failed.
func (p Parser) Test(t *testing.T) (err error) {
	t.Helper()

	if p.Pre != nil {
		err = p.Pre()
		if err != nil {
			t.Log(p.IDStr())
			t.Logf("\t: Unexpected test-setup error: %s\n", err)
			t.Error("\t: error returned by the test 'Pre' func")

			return err
		}
	}

	if p.Post != nil {
		defer func() {
			postErr := p.Post()
			if postErr != nil {
				t.Log(p.IDStr())
				t.Logf("\t: Unexpected test-cleanup error: %s\n", postErr)
				t.Error("\t: error returned by the test 'Post' func")

				err = errors.Join(err, postErr)
			}
		}()
	}

	p.Ps.Parse(p.Args)

	if p.PostParse != nil {
		err = p.PostParse(p.Ps, p.Val)
		if err != nil {
			t.Log(p.IDStr())
			t.Logf("\t: Unexpected post-parsing error: %s\n", err)
			t.Error("\t: error returned by the test 'PostParse' func")

			return err
		}
	}

	errMap := p.Ps.Errors()

	if err = errMap.Matches(p.ExpParseErrors); err != nil {
		t.Log(p.IDStr())
		t.Logf("\t: Unexpected parsing errors: %s\n", err)
		t.Logf("\t: Actual:\n%s\n", errMap)
		t.Logf("\t: Expected:\n%s\n", p.ExpParseErrors)
		t.Error("\t: Parsing failed in an unexpected way\n")

		return err
	}

	if p.CheckFunc != nil {
		if err = p.CheckFunc(p.Val, p.ExpVal); err != nil {
			t.Log(p.IDStr())
			t.Logf("\t: Unexpected error: %s\n", err)
			t.Error("\t: The resultant value is not as expected\n")

			return err
		}
	}

	return nil
}
