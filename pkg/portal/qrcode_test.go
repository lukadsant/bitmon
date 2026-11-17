package portal

import (
	"strings"
	"testing"
)

func TestGenerateQR(t *testing.T) {
	text := "http://192.168.1.3:8080"
	grid, err := GenerateQR(text)
	if err != nil {
		t.Fatalf("GenerateQR failed: %v", err)
	}

	// For a 23-byte URL, Version 2 (25x25) or Version 3 (29x29) is expected
	n := len(grid)
	if n != 25 && n != 29 {
		t.Fatalf("unexpected grid size: %d", n)
	}
	if len(grid[0]) != n {
		t.Fatalf("grid is not square: %dx%d", n, len(grid[0]))
	}

	// Check top-left finder pattern (7x7)
	// Outer border must be black (true)
	for i := 0; i < 7; i++ {
		if !grid[0][i] || !grid[6][i] || !grid[i][0] || !grid[i][6] {
			t.Errorf("top-left finder outer ring mismatch at i=%d", i)
		}
	}
	// Inner border must be white (false)
	for i := 1; i < 6; i++ {
		if grid[1][i] || grid[5][i] || grid[i][1] || grid[i][5] {
			t.Errorf("top-left finder white ring mismatch at i=%d", i)
		}
	}
	// Center 3x3 must be black (true)
	for r := 2; r <= 4; r++ {
		for c := 2; c <= 4; c++ {
			if !grid[r][c] {
				t.Errorf("top-left finder black center mismatch at %d,%d", r, c)
			}
		}
	}
}

func TestRenderQRToTerminal(t *testing.T) {
	text := "http://192.168.1.3:8080"
	output, err := RenderQRToTerminal(text)
	if err != nil {
		t.Fatalf("RenderQRToTerminal failed: %v", err)
	}

	if len(output) == 0 {
		t.Fatalf("empty terminal QR output")
	}

	// Should contain unicode block characters
	if !strings.Contains(output, "▀") && !strings.Contains(output, "█") && !strings.Contains(output, "▄") {
		t.Errorf("expected unicode block characters in terminal QR output")
	}

	// Should have multiple lines
	lines := strings.Split(output, "\n")
	if len(lines) < 10 {
		t.Errorf("expected at least 10 lines, got %d", len(lines))
	}
}
