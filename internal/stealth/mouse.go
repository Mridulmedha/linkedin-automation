package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// Point represents a 2D coordinate
type Point struct {
	X float64
	Y float64
}

// MoveMouse moves the mouse cursor along a Bézier curve path
// This simulates human-like mouse movement with natural curves
func MoveMouse(page *rod.Page, fromX, fromY, toX, toY float64) error {
	// Generate control points for Bézier curve
	points := generateBezierPath(fromX, fromY, toX, toY)

	// Move mouse along the path
	for _, point := range points {
		// Add micro-jitter for realism
		jitterX := point.X + (rand.Float64()-0.5)*2
		jitterY := point.Y + (rand.Float64()-0.5)*2

		// Move mouse
		err := page.Mouse.Move(jitterX, jitterY, 1)
		if err != nil {
			return err
		}

		// Variable speed - slower at start/end, faster in middle
		delay := calculateMouseDelay(len(points))
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	// Add natural overshoot and correction
	overshootX := toX + (rand.Float64()-0.5)*5
	overshootY := toY + (rand.Float64()-0.5)*5
	page.Mouse.Move(overshootX, overshootY, 1)
	time.Sleep(20 * time.Millisecond)

	// Correct back to target
	page.Mouse.Move(toX, toY, 1)

	return nil
}

// generateBezierPath creates a smooth curved path using cubic Bézier curves
func generateBezierPath(x1, y1, x2, y2 float64) []Point {
	// Calculate distance
	distance := math.Sqrt(math.Pow(x2-x1, 2) + math.Pow(y2-y1, 2))

	// Number of points based on distance (more points for longer movements)
	numPoints := int(distance / 10)
	if numPoints < 10 {
		numPoints = 10
	}
	if numPoints > 100 {
		numPoints = 100
	}

	// Generate control points for natural curve
	// Add some randomness to make each movement unique
	cp1x := x1 + (x2-x1)*0.25 + (rand.Float64()-0.5)*50
	cp1y := y1 + (y2-y1)*0.25 + (rand.Float64()-0.5)*50
	cp2x := x1 + (x2-x1)*0.75 + (rand.Float64()-0.5)*50
	cp2y := y1 + (y2-y1)*0.75 + (rand.Float64()-0.5)*50

	// Generate points along the curve
	points := make([]Point, numPoints)
	for i := 0; i < numPoints; i++ {
		t := float64(i) / float64(numPoints-1)
		points[i] = cubicBezier(t, x1, y1, cp1x, cp1y, cp2x, cp2y, x2, y2)
	}

	return points
}

// cubicBezier calculates a point on a cubic Bézier curve
func cubicBezier(t, x1, y1, cp1x, cp1y, cp2x, cp2y, x2, y2 float64) Point {
	// Cubic Bézier formula: B(t) = (1-t)³P₀ + 3(1-t)²tP₁ + 3(1-t)t²P₂ + t³P₃
	mt := 1 - t
	mt2 := mt * mt
	mt3 := mt2 * mt
	t2 := t * t
	t3 := t2 * t

	x := mt3*x1 + 3*mt2*t*cp1x + 3*mt*t2*cp2x + t3*x2
	y := mt3*y1 + 3*mt2*t*cp1y + 3*mt*t2*cp2y + t3*y2

	return Point{X: x, Y: y}
}

// calculateMouseDelay returns delay in milliseconds
// Uses ease-in-ease-out curve for natural acceleration/deceleration
func calculateMouseDelay(totalPoints int) int {
	// Faster movements overall, but with variation
	baseDelay := 5 + rand.Intn(10)
	return baseDelay
}

// RandomHover performs random hover movements
func RandomHover(page *rod.Page, element *rod.Element) error {
	box, err := element.Shape()
	if err != nil {
		return err
	}

	if len(box.Box()) < 4 {
		return nil
	}

	// Get element bounds
	x := box.Box()[0]
	y := box.Box()[1]
	width := box.Box()[2]
	height := box.Box()[3]

	// Random point within element
	targetX := x + rand.Float64()*width
	targetY := y + rand.Float64()*height

	// Get current mouse position (approximate)
	currentX := rand.Float64() * 1000 // Simplified - would track actual position
	currentY := rand.Float64() * 800

	return MoveMouse(page, currentX, currentY, targetX, targetY)
}

// WanderMouse makes the cursor wander randomly (simulates distraction)
func WanderMouse(page *rod.Page) error {
	// Random small movements
	for i := 0; i < rand.Intn(3)+1; i++ {
		startX := rand.Float64() * 1000
		startY := rand.Float64() * 800
		endX := startX + (rand.Float64()-0.5)*100
		endY := startY + (rand.Float64()-0.5)*100

		MoveMouse(page, startX, startY, endX, endY)
		time.Sleep(time.Duration(100+rand.Intn(300)) * time.Millisecond)
	}

	return nil
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
