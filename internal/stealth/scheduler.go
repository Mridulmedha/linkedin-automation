package stealth

import (
	"math/rand"
	"time"
)

// IsWorkingHours checks if current time is within configured working hours
func IsWorkingHours(startHour, endHour int, workDays []int) bool {
	now := time.Now()

	// Check if current day is a working day
	currentDay := int(now.Weekday())
	isWorkDay := false
	for _, day := range workDays {
		if day == currentDay {
			isWorkDay = true
			break
		}
	}

	if !isWorkDay {
		return false
	}

	// Check if current hour is within working hours
	currentHour := now.Hour()
	return currentHour >= startHour && currentHour < endHour
}

// WaitForWorkingHours waits until working hours if currently outside them
func WaitForWorkingHours(startHour, endHour int, workDays []int) {
	for !IsWorkingHours(startHour, endHour, workDays) {
		now := time.Now()
		nextWorkDay := calculateNextWorkDay(now, workDays, startHour)

		waitDuration := nextWorkDay.Sub(now)
		
		// Log wait time (would use logger in real implementation)
		println("Outside working hours. Waiting until:", nextWorkDay.Format("2006-01-02 15:04:05"))
		
		time.Sleep(waitDuration)
	}
}

// calculateNextWorkDay finds the next valid work time
func calculateNextWorkDay(now time.Time, workDays []int, startHour int) time.Time {
	// Start with tomorrow at start hour
	next := time.Date(now.Year(), now.Month(), now.Day(), startHour, 0, 0, 0, now.Location())

	// If we're before start hour today, use today
	if now.Hour() < startHour {
		// Check if today is a work day
		currentDay := int(now.Weekday())
		for _, day := range workDays {
			if day == currentDay {
				return next
			}
		}
	}

	// Otherwise, find next work day
	next = next.Add(24 * time.Hour)
	for i := 0; i < 7; i++ {
		dayOfWeek := int(next.Weekday())
		for _, day := range workDays {
			if day == dayOfWeek {
				return next
			}
		}
		next = next.Add(24 * time.Hour)
	}

	return next
}

// SimulateBreak adds a random break period (lunch, coffee, etc.)
func SimulateBreak() {
	// Breaks can be 5-20 minutes
	breakDuration := 5 + rand.Intn(15)
	println("Taking a break for", breakDuration, "minutes")
	time.Sleep(time.Duration(breakDuration) * time.Minute)
}

// ShouldTakeBreak determines if it's time for a break
// Uses random chance based on time active
func ShouldTakeBreak(minutesActive int) bool {
	// After 60 minutes, 20% chance every check
	if minutesActive > 60 {
		return rand.Float64() < 0.20
	}
	
	// After 30 minutes, 10% chance
	if minutesActive > 30 {
		return rand.Float64() < 0.10
	}

	return false
}

// GetRandomWorkSchedule returns a randomized daily schedule
// Simulates starting work at slightly different times each day
func GetRandomWorkSchedule(baseStartHour, baseEndHour int) (int, int) {
	// Add/subtract up to 30 minutes
	startVariation := rand.Intn(60) - 30 // -30 to +30 minutes
	endVariation := rand.Intn(60) - 30

	start := time.Date(0, 0, 0, baseStartHour, 0, 0, 0, time.UTC).Add(time.Duration(startVariation) * time.Minute)
	end := time.Date(0, 0, 0, baseEndHour, 0, 0, 0, time.UTC).Add(time.Duration(endVariation) * time.Minute)

	return start.Hour(), end.Hour()
}

// ScheduleActivity determines if an activity should be performed now
// Returns true if within working hours and passes random scheduling check
func ScheduleActivity(startHour, endHour int, workDays []int, activityChance float64) bool {
	// Must be within working hours
	if !IsWorkingHours(startHour, endHour, workDays) {
		return false
	}

	// Random chance to perform activity (simulates human inconsistency)
	return rand.Float64() < activityChance
}

// GetHumanizedDelay returns a delay that varies by time of day
// People are typically slower in early morning and late afternoon
func GetHumanizedDelay(baseDelaySeconds int) time.Duration {
	now := time.Now()
	hour := now.Hour()

	multiplier := 1.0

	// Early morning (before 10am) - slower
	if hour < 10 {
		multiplier = 1.5
	}

	// Lunch time (12-1pm) - slower
	if hour >= 12 && hour < 13 {
		multiplier = 1.8
	}

	// Late afternoon (4-5pm) - slower
	if hour >= 16 && hour < 17 {
		multiplier = 1.4
	}

	// Add random variation
	variation := 0.8 + rand.Float64()*0.4 // 0.8 to 1.2

	finalDelay := float64(baseDelaySeconds) * multiplier * variation

	return time.Duration(finalDelay) * time.Second
}

func init() {
	rand.Seed(time.Now().UnixNano())
}
