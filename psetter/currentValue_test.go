package psetter_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/nickwells/param.mod/v7/param"
	"github.com/nickwells/param.mod/v7/psetter"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestCurrentValue(t *testing.T) {
	vBool := true
	setterBool := psetter.Bool{Value: &vBool}
	setterBoolInverted := psetter.Bool{Value: &vBool, Invert: true}

	vDuration := 1 * time.Millisecond
	setterDuration := psetter.Duration{Value: &vDuration}

	vEnumList := []string{"hello", "world"}
	setterEnumList := psetter.EnumList[string]{Value: &vEnumList}

	vEnumMap := map[string]bool{
		"hello": true,
	}
	setterEnumMap := psetter.EnumMap[string]{Value: &vEnumMap}

	vEnum := "Hello, World!"
	setterEnum := psetter.Enum[string]{Value: &vEnum}

	vFloat64 := float64(3.14159)
	setterFloat64 := psetter.Float[float64]{Value: &vFloat64}

	vInt64List := []int64{1, 2}
	setterInt64List := psetter.IntList[int64]{Value: &vInt64List}

	vInt64 := int64(42)
	setterInt64 := psetter.Int[int64]{Value: &vInt64}

	vUint64 := uint64(42)
	setterUint64 := psetter.Uint[uint64]{Value: &vUint64}

	vMap := map[string]bool{
		"hello": true,
	}
	setterMap := psetter.Map[string]{Value: &vMap}

	setterNil := psetter.Nil{}

	vPathname := "/a/b/c"
	setterPathname := psetter.Pathname{Value: &vPathname}

	vRegexp := regexp.MustCompile("[a-z]*")
	setterRegexp := psetter.Regexp{Value: &vRegexp}
	setterRegexpNil := psetter.Regexp{}

	vString := "Hello, World!"
	setterString := psetter.String[string]{Value: &vString}

	vStrList := []string{"hello", "world"}
	setterStrList := psetter.StrList[string]{Value: &vStrList}

	vTimeLocation, _ := time.LoadLocation("UTC")
	setterTimeLocation := psetter.TimeLocation{Value: &vTimeLocation}

	testCases := []struct {
		testhelper.ID
		s      param.Setter
		expVal string
	}{
		{
			ID:     testhelper.MkID("bool - true"),
			s:      setterBool,
			expVal: "true",
		},
		{
			ID:     testhelper.MkID("bool - true"),
			s:      setterBoolInverted,
			expVal: "false",
		},
		{
			ID:     testhelper.MkID("duration - 1ms"),
			s:      setterDuration,
			expVal: "1ms",
		},
		{
			ID:     testhelper.MkID("enumlist - hello,world"),
			s:      setterEnumList,
			expVal: "hello,world",
		},
		{
			ID:     testhelper.MkID("enummap - val=true"),
			s:      setterEnumMap,
			expVal: "hello=true",
		},
		{
			ID:     testhelper.MkID("enum - Hello, World!"),
			s:      setterEnum,
			expVal: "Hello, World!",
		},
		{
			ID:     testhelper.MkID("float64 - 3.14159"),
			s:      setterFloat64,
			expVal: "3.14159",
		},
		{
			ID:     testhelper.MkID("Int64List - 1,2"),
			s:      setterInt64List,
			expVal: "1,2",
		},
		{
			ID:     testhelper.MkID("Int64 - 42"),
			s:      setterInt64,
			expVal: "42",
		},
		{
			ID:     testhelper.MkID("Uint64 - 42"),
			s:      setterUint64,
			expVal: "42",
		},
		{
			ID:     testhelper.MkID("Map - hello=true"),
			s:      setterMap,
			expVal: "hello=true",
		},
		{
			ID:     testhelper.MkID("Nil"),
			s:      setterNil,
			expVal: "none",
		},
		{
			ID:     testhelper.MkID("Pathname - /a/b/c"),
			s:      setterPathname,
			expVal: "/a/b/c",
		},
		{
			ID:     testhelper.MkID("Pathname - /a/b/c"),
			s:      setterPathname,
			expVal: "/a/b/c",
		},
		{
			ID:     testhelper.MkID("Regexp - [a-z]*"),
			s:      setterRegexp,
			expVal: "[a-z]*",
		},
		{
			ID:     testhelper.MkID("RegexpNil - Illegal value"),
			s:      setterRegexpNil,
			expVal: "Illegal value",
		},
		{
			ID:     testhelper.MkID("String - Hello, World!"),
			s:      setterString,
			expVal: "Hello, World!",
		},
		{
			ID:     testhelper.MkID("StrList - hello,world"),
			s:      setterStrList,
			expVal: "hello,world",
		},
		{
			ID:     testhelper.MkID("TimeLocation - UTC"),
			s:      setterTimeLocation,
			expVal: "UTC",
		},
	}

	for _, tc := range testCases {
		cv := tc.s.CurrentValue()
		testhelper.DiffString(t, tc.IDStr(), "CurrentValue", cv, tc.expVal)
	}
}
