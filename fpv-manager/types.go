package main

import "html/template"

// ---- Page data structs ----

type OptionItem struct {
	ID    int
	Label string
}

type FrameOption struct {
	ID     int
	Label  string
	SizeID int
}

type PartOption struct {
	Value string // "type:id", e.g. "prop:3"
	Label string
}

type StatsPage struct {
	ActiveTab    string
	Usage        UsageReport
	TotalFlights int
	FlightDays   int
	TotalMinutes int
	Crashes      int
	TotalDrones  int
	FlyingDrones int
	DroneStats   []DroneStat
	BatteryStats []BatteryStat
	Weeks        []HeatWeek
}

type DroneStat struct {
	ID         int
	Name       string
	Status     string
	Flights    int
	LastFlight string
	DaysSince  int // -1 = never flown
	BarPct     int
}

type BatteryStat struct {
	ID        int
	Label     string
	Sessions  int
	Cycles    int
	LastUsed  string
	DaysSince int // -1 = never used
	BarPct    int
}

type HeatWeek struct {
	MonthLabel string
	Days       []HeatDay
}

type HeatDay struct {
	Date  string
	Count int
	Level int
	Blank bool
}

type DroneListPage struct {
	ActiveTab string
	Drones    []DroneRow
	Groups    []DroneGroup
	Stale     []DroneRow // marked flying but not flown in staleDays
}

type DroneGroup struct {
	Title   string
	Compact bool // small tiles; only recently flown drones get wide cards
	Drones  []DroneRow
}

type DroneRow struct {
	ID             int
	Name           string
	SizeInch       string
	CellLabel      string
	Status         string
	Sub250g        bool
	FlightCount    int
	PacksFlown     int
	FirstPhotoID   int
	HasFlightToday bool
	DaysInStatus   int
	DaysSinceFlown int // -1 = never flown
	LastSessionID  int // latest flight, 0 = none
	LastTitle      string
	LastSub        string // "Sat 19 Dec · Wyndham · 3 min"
}

type DronePhotoRow struct {
	ID           int
	OriginalName string
	Notes        string
}

type DroneLogEntry struct {
	ID            int
	LoggedAt      string
	LoggedAtInput string
	Body          string
}

type DroneTimelineEntry struct {
	Kind    string // "log" or "session"
	SortKey string

	// log fields
	LogID         int
	LoggedAt      string
	LoggedAtInput string
	Body          string

	// session fields
	SessionID    int
	SessionTitle string
	SessionType  string
	Date         string
	DurationMin  int
	Location     string
}

type SpecRow struct {
	Label string
	Value string
}

type DronePage struct {
	ActiveTab    string
	Spare        map[string]map[string]int
	ID           int
	Name         string
	Status       string
	SizeID       int
	CellID       int
	FrameID      int
	FCID         int
	ESCID        int
	VTXID        int
	MotorID      int
	MotorCount   string
	GPSID        int
	RXID         int
	BuildDate    string
	WeightG      string
	Sub250g      bool
	Notes        string
	BatteryNames string
	PropNames    string
	DaysInStatus int
	FlownToday   bool
	Parts        []PartOption
	Batteries    []BatteryCheck
	Photos       []DronePhotoRow
	Timeline     []DroneTimelineEntry
	Spec         []SpecRow
	Sizes        []OptionItem
	Cells        []OptionItem
	Frames       []FrameOption
	FCs          []OptionItem
	ESCs         []OptionItem
	VTXs         []OptionItem
	Motors       []OptionItem
	GPSs         []OptionItem
	RXs          []OptionItem
}

type DroneFormPage struct {
	ActiveTab  string
	Spare      map[string]map[string]int
	Error      string
	ID         int
	Name       string
	FrameID    int
	FCID       int
	ESCID      int
	VTXID      int
	MotorID    int
	MotorCount string
	GPSID      int
	RXID       int
	Status     string
	BuildDate  string
	SizeID     int
	CellID     int
	WeightG    string
	Sub250g    bool
	Notes      string
	Sizes      []OptionItem
	Cells      []OptionItem
	Frames     []FrameOption
	FCs        []OptionItem
	ESCs       []OptionItem
	VTXs       []OptionItem
	Motors     []OptionItem
	GPSs       []OptionItem
	RXs        []OptionItem
	Batteries  []BatteryCheck
	Props      []PropCheck
	Photos     []DronePhotoRow
}

type BatteryListPage struct {
	ActiveTab string
	Batteries []BatteryRow
	Attention []string // packs left charged/empty too long, e.g. "GNB 850 B (charged 4d)"
}

type BatteryRow struct {
	ID           int
	Brand        string
	Name         string
	CellLabel    string
	CapacityMAh  int
	WeightG      *int
	Total        int
	AssignedTo   string
	Count        int
	FirstPhotoID int
	Cycles       int
	LastUsed     string
	DaysSince    int
	Stale        bool
	Packs        []PackChip
}

type BatteryFormPage struct {
	ActiveTab   string
	Packs       []PackChip
	Error       string
	ID          int
	BrandID     int
	CellID      int
	Name        string
	CapacityMAh string
	WeightG     string
	Quantity    string
	Notes       string
	Photos      []DronePhotoRow
	Brands      []OptionItem
	Cells       []OptionItem
}

type PropListPage struct {
	ActiveTab  string
	Propellers []PropRow
}

type PropRow struct {
	ID               int
	Brand            string
	Name             string
	SizeInch         string
	Pitch            string
	BladeCount       int
	Quantity         int
	ReorderThreshold int
	DroneNames       string
	LowStock         bool
	FirstPhotoID     int
}

type PropCheck struct {
	ID      int
	Label   string
	Checked bool
}

type PropFormPage struct {
	ActiveTab        string
	Error            string
	ID               int
	BrandID          int
	SizeID           int
	Name             string
	Pitch            string
	BladeCount       string
	Quantity         string
	ReorderThreshold string
	Notes            string
	Photos           []DronePhotoRow
	Brands           []OptionItem
	Sizes            []OptionItem
}

type LogListPage struct {
	ActiveTab string
	Sessions  []SessionRow
	Months    []LogMonth
	Drones    []LogDrone // filter chips
	Drone     DroneRef   // the drone filtered by; ID 0 = all
	Year      YearStats
	YearQuick YearStats // the same with quick flights counted
}

type DroneRef struct {
	ID   int
	Name string
}

type LogDrone struct {
	DroneRef
	Active    bool
	QuickOnly bool
}

type YearStats struct {
	Year     int
	Sessions int
	Time     string // "1 h 5 min", empty if no minutes are known
	Top      []DroneCount
}

type DroneCount struct {
	DroneRef
	Count  int
	BarPct int
}

// LogMonth is one month of the flight log. Summary counts sessions that are
// shown by default (quick flights are hidden unless turned on in Settings).
type LogMonth struct {
	Label    string
	Summary  string
	Sessions []SessionRow
}

type SessionRow struct {
	ID                int
	Title             string
	DroneNames        string
	Type              string
	SessionDate       string
	DurationMin       int
	Location          string
	Notes             string
	BatteryList       string
	IsQuickFlight     bool
	ChecklistComplete bool
	ListTitle         string // title, else notes, else drone names
	ListSub           string // drones (unless they are the title) · place · batteries
	ListSubPhone      string // minutes · drones · place
	DayName           string // "Sat"
	DayNum            string // "5"
	Drones            []DroneRef
	FirstVideoID      int
}

type BatteryCheck struct {
	ID      int
	Label   string
	Checked bool
	Count   int
}

type DroneCheck struct {
	ID      int
	Label   string
	Checked bool
}

type VideoRow struct {
	ID           int
	OriginalName string
	Notes        string
	DroneID      int
	DroneName    string
}

type PhotoRow struct {
	ID           int
	OriginalName string
	Notes        string
}

type ChecklistItem struct {
	ID        int
	Label     string
	SortOrder int
	Enabled   bool
}

type ChecklistItemFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	Label     string
	SortOrder int
	Enabled   bool
}

type SessionChecklistItem struct {
	Label   string
	Checked bool
}

type SessionFormPage struct {
	ActiveTab            string
	Error                string
	ID                   int
	Title                string
	Type                 string
	SessionDate          string
	DurationMin          string
	Location             string
	Notes                string
	Drones               []DroneCheck
	DroneBatterySections []DroneBatterySection
	Places               []OptionItem
}

type DroneBatterySection struct {
	DroneID   int
	DroneName string
	Batteries []BatteryCheck
}

type SessionDetailPage struct {
	ActiveTab         string
	Packs             []SessionPackRow
	ID                int
	Title             string
	DroneNames        string
	Type              string
	Date              string
	Duration          int
	DurationFromVideo bool   // Duration is the total video length, not typed in
	DateLabel         string // "Sat 5 Dec", with the year if it isn't this one
	IsToday           bool
	Missing           string // what could still be filled in: "place and notes"
	Location          string
	Notes             string
	DroneBatteries    []SessionDroneBatteryRow
	Videos            []VideoRow
	Photos            []PhotoRow
	Drones            []OptionItem
	Checklist         []SessionChecklistItem
}

type SessionDroneBatteryRow struct {
	DroneName   string
	Brand       string
	Name        string
	CellLabel   string
	CapacityMAh int
	Count       int
}

type PlaceListPage struct {
	ActiveTab string
	Places    []PlaceRow
}

type PlaceRow struct {
	ID        int
	Name      string
	ShortName string
	Address   string
	PlaceType string
	Notes     string
	Lat       *float64
	Lng       *float64
	HasCoords bool
	LatStr    string
	LngStr    string
}

type PlaceDetailPage struct {
	ActiveTab string
	PlaceRow
}

type PlaceFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	Name      string
	ShortName string
	Address   string
	PlaceType string
	Notes     string
	Lat       *float64
	Lng       *float64
}

type CellRow struct {
	ID    int
	Label string
}

type RadioProtocolRow struct {
	ID   int
	Name string
}

type RadioProtocolFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	Name      string
}

type MCURow struct {
	ID   int
	Name string
}

type MCUFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	Name      string
}

type SettingsPage struct {
	ActiveTab      string
	Brands         []BrandRow
	Sizes          []SizeRow
	Cells          []CellRow
	RadioProtocols []RadioProtocolRow
	MCUs           []MCURow
	Loggers        []TelemetryLogger
	Config         AppConfig
	ChecklistItems []ChecklistItem
}

type CellFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	Label     string
}

type SizeRow struct {
	ID    int
	Label string
}

type SizeFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	Label     string
}

type BrandRow struct {
	ID   int
	Name string
}

type BrandFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	Name      string
}

type WeatherDay struct {
	Date         string
	RainChance   int
	RainMaxMm    string
	WindSpeedKmh int
	GustSpeedKmh int
	WindDir      string
	TempMax      int
	TempMin      int
	ShortText    string
	HasWind      bool
	DayHours     []DayHour
	When         string    // "Today", "Tomorrow", "Sunday"
	Good         flyWindow // longest good run still ahead
	Care         flyWindow // longest run that is good or caution
	Open         bool      // charts shown on load
	WindMaxLabel string
	WindGuides   []ChartGuide
	RainGuides   []ChartGuide
}

type DayHour struct {
	Label    string // "8" … "17"
	WindBarH int    // 0–100 (% of chart height)
	GustBarH int    // 0–100 (% of chart height)
	RainBarH int    // 0–100 (% of chart height)
	Rating   string // "good", "caution", "bad"
	Past     bool
	Title    string       // tooltip
	WindFill template.CSS // based on speed
}

type ChartGuide struct {
	TopPct int          // 0 = chart top, 100 = chart bottom
	Label  string       // value shown on Y-axis
	Color  template.CSS // dashed guideline
}

type WeatherPage struct {
	ActiveTab             string
	Days                  []WeatherDay
	NextTitle, NextRating string
	NextBetter            string // a later, clearly longer window
	FetchedAt             string
	Error                 string
}

type SessionPackRow struct {
	PackID int
	Drone  string
	Label  string // e.g. "GNB 850 B"
	State  string
}
