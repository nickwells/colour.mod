package colourtesthelper

import (
	"fmt"
	"image/color" //nolint:misspell

	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

// colourPartDiff reports the difference between the two values
func colourPartDiff(exp, act uint8) string {
	if exp == act {
		return "    "
	}

	diff := int(exp) - int(act)
	if diff < 0 {
		diff *= -1
	}

	return fmt.Sprintf("%#02x", diff)
}

// reportRGBADiff reports the difference between the two supplied colours.
func reportRGBADiff(t testhelper.TI,
	name string,
	act, exp color.RGBA, //nolint:misspell
) {
	t.Helper()

	t.Logf("\t: expected %s: R: %#02x, G: %#02x, B: %#02x, A: %#02x\n",
		name,
		exp.R, exp.G, exp.B, exp.A)
	t.Logf("\t:   actual %s: R: %#02x, G: %#02x, B: %#02x, A: %#02x\n",
		name,
		act.R, act.G, act.B, act.A)

	expNameLen := len("expected") + len(name) + 1
	t.Logf("\t: %*s: R: %s, G: %s, B: %s, A: %s\n",
		expNameLen, "diff",
		colourPartDiff(exp.R, act.R),
		colourPartDiff(exp.G, act.G),
		colourPartDiff(exp.B, act.B),
		colourPartDiff(exp.A, act.A))
}

// rgbEquals returns true if the R, G and B parts of the two colours are the
// same. It ignores differences in the Alpha values
func rgbEquals(act, exp color.RGBA) bool { //nolint:misspell
	return act.R == exp.R &&
		act.G == exp.G &&
		act.B == exp.B
}

// reportRGBDiff reports the difference between the two supplied colours. It
// ignores the Alpha values.
func reportRGBDiff(t testhelper.TI,
	name string,
	act, exp color.RGBA, //nolint:misspell
) {
	t.Helper()

	t.Logf("\t: expected %s: R: %#02x, G: %#02x, B: %#02x\n",
		name,
		exp.R, exp.G, exp.B)
	t.Logf("\t:   actual %s: R: %#02x, G: %#02x, B: %#02x\n",
		name,
		act.R, act.G, act.B)

	expNameLen := len("expected") + len(name) + 1
	t.Logf("\t: %*s: R: %s, G: %s, B: %s\n",
		expNameLen, "diff",
		colourPartDiff(exp.R, act.R),
		colourPartDiff(exp.G, act.G),
		colourPartDiff(exp.B, act.B))
}

// DiffRGBA compares the actual against the expected value and reports an
// error if they differ.
func DiffRGBA(t testhelper.TI,
	id, name string,
	act, exp color.RGBA, //nolint:misspell
) bool {
	t.Helper()

	return testhelper.TemplateDiff(t, id, name, act, exp, nil, reportRGBADiff)
}

// DiffRGB compares the actual against the expected value and reports an
// error if they differ - it ignores the Alpha values.
func DiffRGB(t testhelper.TI,
	id, name string,
	act, exp color.RGBA, //nolint:misspell
) bool {
	t.Helper()

	return testhelper.TemplateDiff(t,
		id, name,
		act, exp,
		rgbEquals, reportRGBDiff)
}
