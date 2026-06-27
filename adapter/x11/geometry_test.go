package x11

import (
	"testing"
	"toolkit/core"
)

func TestComputePositionBarBottomLeft(t *testing.T) {
	t.Run("normal bar on 1920x1080", func(t *testing.T) {
		pos := ComputePosition(1920, 1080, 1920, 40, core.PlaceBarBottomLeft)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 1040 {
			t.Errorf("Y = %d, want 1040", pos.Y)
		}
	})

	t.Run("small bar on 1024x768", func(t *testing.T) {
		pos := ComputePosition(1024, 768, 800, 30, core.PlaceBarBottomLeft)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 738 {
			t.Errorf("Y = %d, want 738", pos.Y)
		}
	})

	t.Run("bar taller than screen clamps to top", func(t *testing.T) {
		pos := ComputePosition(800, 600, 800, 900, core.PlaceBarBottomLeft)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 0 {
			t.Errorf("Y = %d, want 0 (clamped)", pos.Y)
		}
	})

	t.Run("bar exactly screen height", func(t *testing.T) {
		pos := ComputePosition(800, 600, 800, 600, core.PlaceBarBottomLeft)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 0 {
			t.Errorf("Y = %d, want 0", pos.Y)
		}
	})
}

func TestComputePositionSampleCentered(t *testing.T) {
	t.Run("standard sample on 1920x1080", func(t *testing.T) {
		pos := ComputePosition(1920, 1080, 800, 600, core.PlaceCentered)
		if pos.X != 560 {
			t.Errorf("X = %d, want 560", pos.X)
		}
		if pos.Y != 240 {
			t.Errorf("Y = %d, want 240", pos.Y)
		}
	})

	t.Run("exact screen size centers to zero", func(t *testing.T) {
		pos := ComputePosition(800, 600, 800, 600, core.PlaceCentered)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 0 {
			t.Errorf("Y = %d, want 0", pos.Y)
		}
	})

	t.Run("window larger than screen clamps to zero", func(t *testing.T) {
		pos := ComputePosition(800, 600, 1920, 1080, core.PlaceCentered)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0 (clamped)", pos.X)
		}
		if pos.Y != 0 {
			t.Errorf("Y = %d, want 0 (clamped)", pos.Y)
		}
	})

	t.Run("odd screen dimensions floor division", func(t *testing.T) {
		pos := ComputePosition(1025, 769, 800, 600, core.PlaceCentered)
		if pos.X != 112 {
			t.Errorf("X = %d, want 112 (floor((1025-800)/2))", pos.X)
		}
		if pos.Y != 84 {
			t.Errorf("Y = %d, want 84 (floor((769-600)/2))", pos.Y)
		}
	})
}

func TestComputePositionZeroScreen(t *testing.T) {
	t.Run("zero screen bar", func(t *testing.T) {
		pos := ComputePosition(0, 0, 800, 600, core.PlaceBarBottomLeft)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 0 {
			t.Errorf("Y = %d, want 0 (clamped)", pos.Y)
		}
	})

	t.Run("zero screen centered", func(t *testing.T) {
		pos := ComputePosition(0, 0, 800, 600, core.PlaceCentered)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 0 {
			t.Errorf("Y = %d, want 0", pos.Y)
		}
	})
}

func TestComputePositionUnknownPlacement(t *testing.T) {
	pos := ComputePosition(1920, 1080, 800, 600, core.WindowPlacement(99))
	// Unknown placement falls through to default (centered).
	if pos.X != 560 || pos.Y != 240 {
		t.Errorf("unknown placement = (%d, %d), want (560, 240)", pos.X, pos.Y)
	}
}

func TestDefaultScreenSize(t *testing.T) {
	gs := DefaultScreenSize()
	if gs.Width != 1920 {
		t.Errorf("Width = %d, want 1920", gs.Width)
	}
	if gs.Height != 1080 {
		t.Errorf("Height = %d, want 1080", gs.Height)
	}
}

func TestComputePositionFloatingBottomRight(t *testing.T) {
	t.Run("normal popup on 1920x1080", func(t *testing.T) {
		pos := ComputePosition(1920, 1080, 360, 380, core.PlaceFloatingBottomRight)
		// X = 1920 - 360 - 8 = 1552
		if pos.X != 1552 {
			t.Errorf("X = %d, want 1552", pos.X)
		}
		// Y = 1080 - 380 - 44 = 656
		if pos.Y != 656 {
			t.Errorf("Y = %d, want 656", pos.Y)
		}
	})

	t.Run("small screen 1024x768", func(t *testing.T) {
		pos := ComputePosition(1024, 768, 360, 380, core.PlaceFloatingBottomRight)
		// X = 1024 - 360 - 8 = 656
		if pos.X != 656 {
			t.Errorf("X = %d, want 656", pos.X)
		}
		// Y = 768 - 380 - 44 = 344
		if pos.Y != 344 {
			t.Errorf("Y = %d, want 344", pos.Y)
		}
	})

	t.Run("window larger than screen clamps to zero", func(t *testing.T) {
		pos := ComputePosition(800, 600, 1920, 1080, core.PlaceFloatingBottomRight)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0 (clamped)", pos.X)
		}
		if pos.Y != 0 {
			t.Errorf("Y = %d, want 0 (clamped)", pos.Y)
		}
	})
}

func TestComputePositionEdgeCases(t *testing.T) {
	t.Run("zero window dimensions bar", func(t *testing.T) {
		pos := ComputePosition(1920, 1080, 0, 0, core.PlaceBarBottomLeft)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 1080 {
			t.Errorf("Y = %d, want 1080", pos.Y)
		}
	})

	t.Run("zero window dimensions centered", func(t *testing.T) {
		pos := ComputePosition(1920, 1080, 0, 0, core.PlaceCentered)
		if pos.X != 960 {
			t.Errorf("X = %d, want 960", pos.X)
		}
		if pos.Y != 540 {
			t.Errorf("Y = %d, want 540", pos.Y)
		}
	})

	t.Run("single pixel bar", func(t *testing.T) {
		pos := ComputePosition(1024, 768, 1, 1, core.PlaceBarBottomLeft)
		if pos.X != 0 {
			t.Errorf("X = %d, want 0", pos.X)
		}
		if pos.Y != 767 {
			t.Errorf("Y = %d, want 767", pos.Y)
		}
	})

	t.Run("single pixel centered", func(t *testing.T) {
		pos := ComputePosition(1024, 768, 1, 1, core.PlaceCentered)
		// (1024-1)/2 = 511, (768-1)/2 = 383
		if pos.X != 511 {
			t.Errorf("X = %d, want 511", pos.X)
		}
		if pos.Y != 383 {
			t.Errorf("Y = %d, want 383", pos.Y)
		}
	})
}
