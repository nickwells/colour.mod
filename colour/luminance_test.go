package colour_test

import (
	"image/color" //nolint:misspell
	"testing"

	"github.com/nickwells/colour.mod/v2/colour"
	"github.com/nickwells/testhelper.mod/v3/testhelper"
)

func TestRelativeLuminance(t *testing.T) {
	testCases := []struct {
		testhelper.ID
		c     color.RGBA //nolint:misspell
		expRL float64
	}{
		{
			ID:    testhelper.MkID("black"),
			c:     colour.Black(),
			expRL: 0.0,
		},
		{
			ID:    testhelper.MkID("white"),
			c:     colour.White(),
			expRL: 1.0,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.Name, func(t *testing.T) {
			rl := colour.RelativeLuminance(tc.c)
			testhelper.DiffFloat(t,
				tc.IDStr(), "relative luminance",
				rl, tc.expRL, 0.00001)
		})
	}
}
