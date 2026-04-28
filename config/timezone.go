package config

import (
	"log"
	"time"
)

var AppTimezone *time.Location

// InitTimezone initializes the application timezone from config
func InitTimezone(timezone string) error {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		log.Printf("Failed to load timezone %s, using UTC: %v", timezone, err)
		AppTimezone = time.UTC
		return err
	}

	AppTimezone = loc
	log.Printf("Application timezone set to: %s", timezone)
	return nil
}

// Now returns the current time in the application timezone
func Now() time.Time {
	if AppTimezone == nil {
		return time.Now().UTC()
	}
	return time.Now().In(AppTimezone)
}

// ParseInTimezone parses a time string in the application timezone
func ParseInTimezone(layout, value string) (time.Time, error) {
	if AppTimezone == nil {
		return time.Parse(layout, value)
	}
	return time.ParseInLocation(layout, value, AppTimezone)
}
