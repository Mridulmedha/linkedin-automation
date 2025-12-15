package stealth

import (
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// ScrollNaturally scrolls the page with human-like behavior
// - Variable scroll speeds
// - Natural acceleration/deceleration
// - Occasional scroll-backs
// - Viewport-aware scrolling
func ScrollNaturally(page *rod.Page, targetY int) error {
	// Get current scroll position
	currentY, err := page.Eval("window.pageYOffset")
	if err != nil {
		return err
	}

	startY := int(currentY.Value.Int())
	distance := targetY - startY

	// If already at position, do nothing
	if distance == 0 {
		return nil
	}

	// Scroll in chunks with varying speeds
	direction := 1
	if distance < 0 {
		direction = -1
		distance = -distance
	}

	scrolled := 0
	for scrolled < distance {
		// Random scroll amount (50-200 pixels)
		scrollAmount := 50 + rand.Intn(150)
		if scrolled+scrollAmount > distance {
			scrollAmount = distance - scrolled
		}

		// Perform scroll
		scrollY := direction * scrollAmount
		err = page.Eval(`window.scrollBy(0, ` + string(rune(scrollY)) + `)`)
		if err != nil {
			return err
		}

		scrolled += scrollAmount

		// Variable delay between scrolls (simulates scroll wheel or trackpad)
		delay := 50 + rand.Intn(150)
		time.Sleep(time.Duration(delay) * time.Millisecond)

		// Occasionally scroll back a bit (realistic browsing)
		if rand.Float64() < 0.1 && scrolled < distance {
			backScroll := rand.Intn(30) + 10
			page.Eval(`window.scrollBy(0, ` + string(rune(-direction*backScroll)) + `)`)
			time.Sleep(time.Duration(100+rand.Intn(200)) * time.Millisecond)
		}
	}

	return nil
}

// ScrollToElement scrolls to make an element visible with natural behavior
func ScrollToElement(page *rod.Page, element *rod.Element) error {
	// Get element position
	box, err := element.Shape()
	if err != nil {
		return err
	}

	if len(box.Box()) < 2 {
		return nil
	}

	elementY := int(box.Box()[1])

	// Get viewport height
	viewportHeight, err := page.Eval("window.innerHeight")
	if err != nil {
		return err
	}

	// Calculate target scroll position (center element in viewport)
	targetY := elementY - int(viewportHeight.Value.Int())/2

	if targetY < 0 {
		targetY = 0
	}

	return ScrollNaturally(page, targetY)
}

// RandomScroll performs random scrolling behavior (browsing simulation)
func RandomScroll(page *rod.Page, minScrolls, maxScrolls int) error {
	numScrolls := minScrolls + rand.Intn(maxScrolls-minScrolls+1)

	for i := 0; i < numScrolls; i++ {
		// Random scroll direction and amount
		direction := 1
		if rand.Float64() < 0.3 {
			direction = -1 // 30% chance to scroll up
		}

		amount := (100 + rand.Intn(300)) * direction

		// Perform scroll
		page.Mouse.Scroll(0, float64(amount), 1)

		// Random delay between scrolls
		delay := 300 + rand.Intn(1000)
		time.Sleep(time.Duration(delay) * time.Millisecond)

		// Occasionally pause longer (reading content)
		if rand.Float64() < 0.3 {
			readingPause := 1000 + rand.Intn(3000)
			time.Sleep(time.Duration(readingPause) * time.Millisecond)
		}
	}

	return nil
}

// ScrollToBottom scrolls to the bottom of the page naturally
func ScrollToBottom(page *rod.Page) error {
	// Get page height
	pageHeight, err := page.Eval("document.body.scrollHeight")
	if err != nil {
		return err
	}

	targetY := int(pageHeight.Value.Int())
	return ScrollNaturally(page, targetY)
}

// ScrollWithMomentum simulates scroll with momentum (like mobile/trackpad)
func ScrollWithMomentum(page *rod.Page, targetDistance int) error {
	// Calculate momentum curve
	direction := 1
	if targetDistance < 0 {
		direction = -1
		targetDistance = -targetDistance
	}

	// Start with fast scroll, gradually slow down
	scrolled := 0
	velocity := 200 // Initial velocity

	for scrolled < targetDistance && velocity > 5 {
		scrollAmount := velocity
		if scrolled+scrollAmount > targetDistance {
			scrollAmount = targetDistance - scrolled
		}

		// Scroll
		page.Mouse.Scroll(0, float64(direction*scrollAmount), 1)
		scrolled += scrollAmount

		// Decelerate
		velocity = int(float64(velocity) * 0.7)

		// Delay
		time.Sleep(time.Duration(50+rand.Intn(50)) * time.Millisecond)
	}

	return nil
}
