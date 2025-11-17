package homekitqr

// Category represents a HomeKit accessory category
type Category string

// HomeKit accessory categories
// Reference: https://github.com/maximkulkin/esp-homekit/blob/master/include/homekit/types.h#L41
const (
	CategoryOther              Category = "other"
	CategoryBridge             Category = "bridge"
	CategoryFan                Category = "fan"
	CategoryGarage             Category = "garage"
	CategoryLightbulb          Category = "lightbulb"
	CategoryDoorLock           Category = "doorLock"
	CategoryOutlet             Category = "outlet"
	CategorySwitch             Category = "switch"
	CategoryThermostat         Category = "thermostat"
	CategorySensor             Category = "sensor"
	CategorySecuritySystem     Category = "securitySystem"
	CategoryDoor               Category = "door"
	CategoryWindow             Category = "window"
	CategoryWindowCovering     Category = "windowCovering"
	CategoryProgrammableSwitch Category = "programmableSwitch"
	CategoryRangeExtender      Category = "rangeExtender"
	CategoryIPCamera           Category = "ipCamera"
	CategoryVideoDoorBell      Category = "videoDoorBell"
	CategoryAirPurifier        Category = "airPurifier"
	CategoryHeater             Category = "heater"
	CategoryAirConditioner     Category = "airConditioner"
	CategoryHumidifier         Category = "humidifier"
	CategoryDehumidifier       Category = "dehumidifier"
	CategoryAppleTV            Category = "appleTv"
	CategorySpeaker            Category = "speaker"
	CategoryAirport            Category = "airport"
	CategorySprinkler          Category = "sprinkler"
	CategoryFaucet             Category = "faucet"
	CategoryShowerHead         Category = "showerHead"
	CategoryTelevision         Category = "television"
	CategoryTargetController   Category = "targetController"
)

// categories maps category names to their numeric IDs
var categories = map[Category]int{
	CategoryOther:              1,
	CategoryBridge:             2,
	CategoryFan:                3,
	CategoryGarage:             4,
	CategoryLightbulb:          5,
	CategoryDoorLock:           6,
	CategoryOutlet:             7,
	CategorySwitch:             8,
	CategoryThermostat:         9,
	CategorySensor:             10,
	CategorySecuritySystem:     11,
	CategoryDoor:               12,
	CategoryWindow:             13,
	CategoryWindowCovering:     14,
	CategoryProgrammableSwitch: 15,
	CategoryRangeExtender:      16,
	CategoryIPCamera:           17,
	CategoryVideoDoorBell:      18,
	CategoryAirPurifier:        19,
	CategoryHeater:             20,
	CategoryAirConditioner:     21,
	CategoryHumidifier:         22,
	CategoryDehumidifier:       23,
	CategoryAppleTV:            24,
	CategorySpeaker:            26,
	CategoryAirport:            27,
	CategorySprinkler:          28,
	CategoryFaucet:             29,
	CategoryShowerHead:         30,
	CategoryTelevision:         31,
	CategoryTargetController:   32,
}

// CategoryID returns the numeric ID for a category
func CategoryID(category Category) (int, bool) {
	id, ok := categories[category]
	return id, ok
}

// ValidCategory checks if a category is valid
func ValidCategory(category Category) bool {
	_, ok := categories[category]
	return ok
}

// AllCategories returns a list of all valid categories
func AllCategories() []Category {
	cats := make([]Category, 0, len(categories))
	for cat := range categories {
		cats = append(cats, cat)
	}
	return cats
}
