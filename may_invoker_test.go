package fo

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func ExampleNewMay() {
	errFn := func() (string, error) {
		return "", errors.New("an error")
	}

	may := NewMay[string]()
	res1 := may.Invoke(errFn())

	errNilFn := func() (string, error) {
		return "success", nil
	}

	res2 := may.Invoke(errNilFn())

	fmt.Println(strings.Join([]string{res1, res2}, ","))
	// Output: ,success
}

func ExampleMayInvoker_Use() {
	var outErr error

	handler := func(err error, v ...any) {
		outErr = err
	}

	may := NewMay[string]().Use(handler)
	res := may.Invoke(func() (string, error) {
		return "", errors.New("an error")
	}())

	fmt.Println(strings.Join([]string{res, outErr.Error()}, ","))
	// Output:  ,an error
}

func TestNewMayX(t *testing.T) {
	t.Parallel()

	t.Run("May0", func(t *testing.T) {
		t.Parallel()

		handler := func(err error, messageArgs ...any) {
			assert.Equal(t, assert.AnError, err)
			assert.Equal(t, 0, len(messageArgs))
		}

		may := NewMay0().Use(handler)

		errFn := func() error {
			return assert.AnError
		}

		may.Invoke(errFn())

		nilErrFn := func() error {
			return nil
		}

		may.Invoke(nilErrFn())
	})

	t.Run("May", func(t *testing.T) {
		t.Parallel()

		handler := func(err error, messageArgs ...any) {
			assert.Equal(t, assert.AnError, err)
			assert.Equal(t, 0, len(messageArgs))
		}

		may := NewMay[string]().Use(handler)

		errFn := func() (string, error) {
			return "", assert.AnError
		}

		res := may.Invoke(errFn())
		assert.Empty(t, res)

		nilErrFn := func() (string, error) {
			return "success", nil
		}

		res = may.Invoke(nilErrFn())
		assert.Equal(t, "success", res)
	})

	t.Run("May1", func(t *testing.T) {
		t.Parallel()

		handler := func(err error, messageArgs ...any) {
			assert.Equal(t, assert.AnError, err)
			assert.Equal(t, 0, len(messageArgs))
		}

		may := NewMay1[string]().Use(handler)

		errFn := func() (string, error) {
			return "", assert.AnError
		}

		res := may.Invoke(errFn())
		assert.Empty(t, res)

		nilErrFn := func() (string, error) {
			return "success", nil
		}

		res = may.Invoke(nilErrFn())
		assert.Equal(t, "success", res)
	})

	t.Run("May2", func(t *testing.T) {
		t.Parallel()

		handler := func(err error, messageArgs ...any) {
			assert.Equal(t, assert.AnError, err)
			assert.Equal(t, 0, len(messageArgs))
		}

		may := NewMay2[string, int]().Use(handler)

		errFn := func() (string, int, error) {
			return "", 0, assert.AnError
		}

		res1, res2 := may.Invoke(errFn())
		assert.Empty(t, res1)
		assert.Zero(t, res2)

		nilErrFn := func() (string, int, error) {
			return "success", 1, nil
		}

		res1, res2 = may.Invoke(nilErrFn())
		assert.Equal(t, "success", res1)
		assert.Equal(t, 1, res2)
	})

	t.Run("May3", func(t *testing.T) {
		t.Parallel()

		handler := func(err error, messageArgs ...any) {
			assert.Equal(t, assert.AnError, err)
			assert.Equal(t, 0, len(messageArgs))
		}

		may := NewMay3[string, int, bool]().Use(handler)

		errFn := func() (string, int, bool, error) {
			return "", 0, false, assert.AnError
		}

		res1, res2, res3 := may.Invoke(errFn())
		assert.Empty(t, res1)
		assert.Zero(t, res2)
		assert.False(t, res3)

		nilErrFn := func() (string, int, bool, error) {
			return "success", 1, true, nil
		}

		res1, res2, res3 = may.Invoke(nilErrFn())
		assert.Equal(t, "success", res1)
		assert.Equal(t, 1, res2)
		assert.True(t, res3)
	})

	t.Run("May4", func(t *testing.T) {
		t.Parallel()

		handler := func(err error, messageArgs ...any) {
			assert.Equal(t, assert.AnError, err)
			assert.Equal(t, 0, len(messageArgs))
		}

		may := NewMay4[string, int, bool, float64]().Use(handler)

		errFn := func() (string, int, bool, float64, error) {
			return "", 0, false, 0.0, assert.AnError
		}

		res1, res2, res3, res4 := may.Invoke(errFn())
		assert.Empty(t, res1)
		assert.Zero(t, res2)
		assert.False(t, res3)
		assert.Zero(t, res4)

		nilErrFn := func() (string, int, bool, float64, error) {
			return "success", 1, true, 1.1, nil
		}

		res1, res2, res3, res4 = may.Invoke(nilErrFn())
		assert.Equal(t, "success", res1)
		assert.Equal(t, 1, res2)
		assert.True(t, res3)
		assert.Equal(t, 1.1, res4)
	})

	t.Run("May5", func(t *testing.T) {
		t.Parallel()

		handler := func(err error, messageArgs ...any) {
			assert.Equal(t, assert.AnError, err)
			assert.Equal(t, 0, len(messageArgs))
		}

		type testStruct struct {
			name string
		}

		may := NewMay5[string, int, bool, float64, *testStruct]().Use(handler)

		errFn := func() (string, int, bool, float64, *testStruct, error) {
			return "", 0, false, 0.0, nil, assert.AnError
		}

		res1, res2, res3, res4, res5 := may.Invoke(errFn())
		assert.Empty(t, res1)
		assert.Zero(t, res2)
		assert.False(t, res3)
		assert.Zero(t, res4)
		assert.Nil(t, res5)

		nilErrFn := func() (string, int, bool, float64, *testStruct, error) { //nolint:unparam
			return "success", 1, true, 1.1, &testStruct{name: "bar"}, nil
		}

		res1, res2, res3, res4, res5 = may.Invoke(nilErrFn())
		assert.Equal(t, "success", res1)
		assert.Equal(t, 1, res2)
		assert.True(t, res3)
		assert.Equal(t, 1.1, res4)
		assert.Equal(t, "bar", res5.name)
	})

	t.Run("May6", func(t *testing.T) {
		t.Parallel()

		handler := func(err error, messageArgs ...any) {
			assert.Equal(t, assert.AnError, err)
			assert.Equal(t, 0, len(messageArgs))
		}

		type testStruct struct {
			name string
		}

		may := NewMay6[string, int, bool, float64, *testStruct, map[string]string]().Use(handler)

		errFn := func() (string, int, bool, float64, *testStruct, map[string]string, error) {
			return "", 0, false, 0.0, nil, nil, assert.AnError
		}

		res1, res2, res3, res4, res5, res6 := may.Invoke(errFn())
		assert.Empty(t, res1)
		assert.Zero(t, res2)
		assert.False(t, res3)
		assert.Zero(t, res4)
		assert.Nil(t, res5)
		assert.Nil(t, res6)

		nilErrFn := func() (string, int, bool, float64, *testStruct, map[string]string, error) { //nolint:unparam
			return "success", 1, true, 1.1, &testStruct{name: "bar"}, map[string]string{"foo": "bar"}, nil
		}

		res1, res2, res3, res4, res5, res6 = may.Invoke(nilErrFn())
		assert.Equal(t, "success", res1)
		assert.Equal(t, 1, res2)
		assert.True(t, res3)
		assert.Equal(t, 1.1, res4)
		assert.Equal(t, "bar", res5.name)
		assert.Equal(t, "bar", res6["foo"])
	})
}

func BenchmarkNewMay(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewMay0()
	}
}

func BenchmarkNewMayInvoke(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewMay[string]().Invoke(func() (string, error) {
			return "string", errors.New("error")
		}())
	}
}

func BenchmarkNewMayUse(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewMay0().Use(func(err error, messageArgs ...any) {
			// noop
		})
	}
}

func ExampleMayInvoker0_May() {
	parsePort := func(s string) (int, error) {
		if s == "" {
			return 0, errors.New("empty port")
		}

		return len(s), nil
	}
	parseName := func(s string) (string, error) {
		if s == "" {
			return "", errors.New("empty name")
		}

		return strings.ToUpper(s), nil
	}

	may := NewMay0()
	cfg := struct {
		Name string
		Port int
	}{
		Name: may.May(parseName("db")),
		Port: may.May(parsePort("")),
	}

	fmt.Println(cfg.Name, cfg.Port, may.CollectAsError())
	// Output: DB 0 empty port
}

func TestMayInvoker0May(t *testing.T) {
	t.Run("returns the value and collects nothing on a nil error", func(t *testing.T) {
		may := NewMay0()

		assert.Equal(t, 42, may.May(42, nil))
		assert.Equal(t, "ok", may.May("ok", error(nil)))
		assert.NoError(t, may.CollectAsError())
	})

	t.Run("collects the errors of calls that return different types", func(t *testing.T) {
		errA := errors.New("a")
		errB := errors.New("b")
		may := NewMay0()

		n := may.May(func() (int, error) { return 1, errA }())
		s, err := func() (string, error) { return "", errB }()
		s = may.May(s, err, "build %s", "name")

		assert.Equal(t, 1, n)
		assert.Empty(t, s)
		assert.ErrorIs(t, may.CollectAsError(), errA)
		assert.ErrorIs(t, may.CollectAsError(), errB)
		assert.EqualError(t, may.CollectAsErrors()[1], "build name: b")
	})

	t.Run("calls the handlers registered with Use", func(t *testing.T) {
		var handled []error

		may := NewMay0().Use(func(err error, _ ...any) { handled = append(handled, err) })
		_ = may.May(0, errors.New("x"))

		assert.Len(t, handled, 1)
	})

	t.Run("treats a false ok as an error", func(t *testing.T) {
		may := NewMay0()

		_ = may.May("", false)

		assert.Len(t, may.CollectAsErrors(), 1)
	})
}

func TestMayInvoker0MayN(t *testing.T) {
	errX := errors.New("x")

	t.Run("returns every value and collects nothing on a nil error", func(t *testing.T) {
		may := NewMay0()

		may.May0(nil)
		assert.Equal(t, 1, may.May1(1, nil))

		a2, b2 := may.May2(1, "b", nil)
		assert.Equal(t, 1, a2)
		assert.Equal(t, "b", b2)

		a3, b3, c3 := may.May3(1, "b", true, nil)
		assert.Equal(t, []any{1, "b", true}, []any{a3, b3, c3})

		a4, b4, c4, d4 := may.May4(1, "b", true, 4.0, nil)
		assert.Equal(t, []any{1, "b", true, 4.0}, []any{a4, b4, c4, d4})

		a5, b5, c5, d5, e5 := may.May5(1, "b", true, 4.0, 'e', nil)
		assert.Equal(t, []any{1, "b", true, 4.0, 'e'}, []any{a5, b5, c5, d5, e5})

		a6, b6, c6, d6, e6, f6 := may.May6(1, "b", true, 4.0, 'e', uint(6), nil)
		assert.Equal(t, []any{1, "b", true, 4.0, 'e', uint(6)}, []any{a6, b6, c6, d6, e6, f6})

		assert.NoError(t, may.CollectAsError())
	})

	t.Run("collects one error per call across arities", func(t *testing.T) {
		may := NewMay0()

		may.May0(errX)
		_ = may.May1(0, errX)
		_, _ = may.May2(0, "", errX)
		_, _, _ = may.May3(0, "", false, errX)
		_, _, _, _ = may.May4(0, "", false, 0.0, errX)
		_, _, _, _, _ = may.May5(0, "", false, 0.0, 'e', errX)
		_, _, _, _, _, _ = may.May6(0, "", false, 0.0, 'e', uint(0), errX, "call %d", 6)

		errs := may.CollectAsErrors()
		assert.Len(t, errs, 7)
		assert.ErrorIs(t, may.CollectAsError(), errX)
		assert.EqualError(t, errs[6], "call 6: x")
	})

	t.Run("accepts a multi-value call directly", func(t *testing.T) {
		may := NewMay0()
		pair := func() (int, string, error) { return 2, "two", nil }

		n, s := may.May2(pair())

		assert.Equal(t, 2, n)
		assert.Equal(t, "two", s)
		assert.NoError(t, may.CollectAsError())
	})
}
