package main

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
}

type DroneGroup struct {
	Title  string
	Drones []DroneRow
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

type InventoryPage struct {
	ActiveTab string
	Frames    []FrameRow
	FCs       []FCRow
	ESCs      []ESCRow
	Motors    []MotorRow
	VTXs      []VTXRow
	GPSs      []GPSRow
	RXs       []RXRow
}

type GPSRow struct {
	ID           int
	Brand        string
	Name         string
	Total        int
	Installed    int
	Available    int
	InstalledOn  string
	FirstPhotoID int
}

type RXRow struct {
	ID           int
	Brand        string
	Name         string
	Protocol     string
	Total        int
	Installed    int
	Available    int
	InstalledOn  string
	FirstPhotoID int
}

type GPSFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	BrandID   int
	Name      string
	Notes     string
	Quantity  string
	Photos    []DronePhotoRow
	Brands    []OptionItem
}

type RXFormPage struct {
	ActiveTab  string
	Error      string
	ID         int
	BrandID    int
	Name       string
	ProtocolID int
	Notes      string
	Quantity   string
	Photos     []DronePhotoRow
	Brands     []OptionItem
	Protocols  []OptionItem
}

type FrameRow struct {
	ID           int
	Brand        string
	Name         string
	SizeInch     string
	WeightG      string
	Total        int
	Installed    int
	Available    int
	InstalledOn  string
	FirstPhotoID int
}

type FCRow struct {
	ID           int
	Brand        string
	Name         string
	MCU          string
	Firmware     string
	Total        int
	Installed    int
	Available    int
	InstalledOn  string
	FirstPhotoID int
}

type ESCRow struct {
	ID            int
	Brand         string
	Name          string
	CurrentRating string
	CellMax       string
	Total         int
	Installed     int
	Available     int
	InstalledOn   string
	FirstPhotoID  int
}

type MotorRow struct {
	ID           int
	Brand        string
	Name         string
	StatorSize   string
	KV           string
	Total        int
	Installed    int
	Available    int
	InstalledOn  string
	FirstPhotoID int
}

type VTXRow struct {
	ID           int
	Brand        string
	Name         string
	Total        int
	Installed    int
	Available    int
	InstalledOn  string
	FirstPhotoID int
}

type FrameFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	BrandID   int
	SizeID    int
	Name      string
	WeightG   string
	Notes     string
	Quantity  string
	Photos    []DronePhotoRow
	Brands    []OptionItem
	Sizes     []OptionItem
}

type FCFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	BrandID   int
	Name      string
	MCUID     int
	Firmware  string
	Notes     string
	Quantity  string
	Photos    []DronePhotoRow
	Brands    []OptionItem
	MCUs      []OptionItem
}

type ESCFormPage struct {
	ActiveTab     string
	Error         string
	ID            int
	BrandID       int
	Name          string
	CurrentRating string
	CellMaxID     int
	Notes         string
	Quantity      string
	Photos        []DronePhotoRow
	Brands        []OptionItem
	Cells         []OptionItem
}

type MotorFormPage struct {
	ActiveTab  string
	Error      string
	ID         int
	BrandID    int
	Name       string
	StatorSize string
	KV         string
	Notes      string
	Quantity   string
	Photos     []DronePhotoRow
	Brands     []OptionItem
}

type VTXFormPage struct {
	ActiveTab string
	Error     string
	ID        int
	BrandID   int
	Name      string
	WeightG   string
	Notes     string
	Quantity  string
	Photos    []DronePhotoRow
	Brands    []OptionItem
}

type BatteryListPage struct {
	ActiveTab string
	Batteries []BatteryRow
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
}

type BatteryFormPage struct {
	ActiveTab   string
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
	MonthLabel        string   // set on the first session of each month
	DayLabel          string   // e.g. "Sat 5"
	DayName           string   // "Sat"
	DayNum            string   // "5"
	Drones            []string // DroneNames split, for chips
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
	ActiveTab      string
	ID             int
	Title          string
	DroneNames     string
	Type           string
	Date           string
	Duration       int
	Location       string
	Notes          string
	DroneBatteries []SessionDroneBatteryRow
	Videos         []VideoRow
	Photos         []PhotoRow
	Drones         []OptionItem
	Checklist      []SessionChecklistItem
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
	ExtendedText string
	IconDesc     string
	HasWind      bool
	FlyRating    string // "good", "caution", "bad"
	DayHours     []DayHour
	WindMaxLabel string
	WindGuides   []ChartGuide
	RainGuides   []ChartGuide
}

type DayHour struct {
	Label    string // "8" … "17"
	WindBarH int    // 0–100 (% of chart height)
	GustBarH int    // 0–100 (% of chart height)
	RainBarH int    // 0–100 (% of chart height)
	WindFill string // hex color based on speed
}

type ChartGuide struct {
	TopPct int    // 0 = chart top, 100 = chart bottom
	Label  string // value shown on Y-axis
	Color  string // CSS color for the dashed guideline
}

type WeatherPage struct {
	ActiveTab string
	Days      []WeatherDay
	FetchedAt string
	Error     string
}
