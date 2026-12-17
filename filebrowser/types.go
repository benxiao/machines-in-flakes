package main

import (
	"html/template"
	"time"
)

// ---- Data structs ----

type BrowsePage struct {
	ActiveTab     string
	IsAdmin       bool
	Paths         []PathRow  // sidebar
	CurrentRoot   string     // abs path of active sidebar entry
	Dir           string
	DirName       string
	Breadcrumbs   []Breadcrumb
	Subdirs       []SubdirRow
	Entries       []Entry // Subdirs and Files in display order (see mergeEntries)
	Files         []FileRow
	Playlists     []PlaylistRow
	PlaylistsJSON template.JS
	DirAlbumArt   string
	Tracks        []TrackRow // audio files in track order, when AudioFolder
	AudioFolder   bool       // mostly music: opens as a track list
	FolderIndex   bool       // only folders, mostly without covers: opens as a folder list
	VideoFolder   bool       // mostly video: 16:9 tiles, rows on phones
	SortBy        string
	InArchive     bool // browsing inside an archive (zip/rar): read-only, no upload/mutations
}

type PlaylistRow struct {
	ID        int64
	Name      string
	ItemCount int
}

type PlaylistItem struct {
	ID         int64
	Path       string
	Name       string
	FileType   string
	WatchCount int64
	Speed      float64 // remembered playback speed; 0 = normal (1x)
}

type FavoriteItem struct {
	Path       string
	Name       string
	Dir        string
	IsFolder   bool
	StartIdx   int
	EndIdx     int
	TrackCount int
}

type FolderPlayPage struct {
	ActiveTab string
	IsAdmin   bool
	Folder    string
	Dir       string
	Parent    string // name of the folder above, for the back link
	Cover     string // album art in the folder, or ""
	StartIdx  int
	Items     []PlaylistItem
}

type PlaylistState struct {
	CurrentIndex int
	PositionSec  float64
}

type PlaylistsPage struct {
	ActiveTab string
	IsAdmin   bool
	Playlists []PlaylistRow
	Error     string
}

type PlaylistDetailPage struct {
	ActiveTab string
	IsAdmin   bool
	ID        int64
	Name      string
	Items     []PlaylistItem
	State     PlaylistState
}

type Breadcrumb struct {
	Name    string
	Path    string
	Current bool
}

type SubdirRow struct {
	AbsPath      string
	Name         string
	AlbumArt     string // abs path of cover image inside this dir, empty if none
	ModifiedAt   string
	ModTime      time.Time
	LastOpened   time.Time // zero if never opened by this user
	LastOpenedAt string    // pre-formatted LastOpened, or "Never"
}

// Entry is one row of a directory listing: exactly one of Dir or File is set.
type Entry struct {
	Dir  *SubdirRow
	File *FileRow
}

type FileRow struct {
	AbsPath      string
	Filename     string
	Extension    string
	FileType     string
	SizeBytes    int64
	Size         string
	ModifiedAt   string
	WatchCount   int64
	ModTime      time.Time
	LastOpened   time.Time // zero if never opened by this user
	LastOpenedAt string    // pre-formatted LastOpened, or "Never"
	AlbumArt     string    // for archives: virtual path of a cover image inside the zip/rar, empty if none
	Favorite     bool      // audio file in this user's favorites
}

type GrantedUserRow struct {
	UserID   int64
	Username string
}

type AdminPathRow struct {
	ID      int64
	Path    string
	Granted bool
}

type UserDetailPage struct {
	ActiveTab string
	IsAdmin   bool
	ID        int64
	Username  string
	AllPaths  []AdminPathRow
}

type PathsPage struct {
	ActiveTab string
	Paths     []PathRow
	Error     string
}

type RecentItem struct {
	Path         string
	Filename     string
	FileType     string
	Dir          string
	WatchCount   int64
	UpdatedAt    string
	AddedAt      string // pre-formatted mtime, "Recently added" section only
	PositionSec  float64
	AlbumArt     string
	Context      string // "playlist", "favorites", or "" (plain folder)
	ContextID    int64
	ContextStart int
	ProgressPct  int    // 0 when the length isn't known
	ResumeLabel  string // "12 min left", or "12 min in" when the length isn't known
	Title        string // file name without extension
	Folder       string // name of the folder it's in
}

type RecentPage struct {
	ActiveTab  string
	IsAdmin    bool
	Continuing []RecentItem // in-progress items (saved mid-file position), newest played first
	Added      []RecentItem // newest files in the library by filesystem mtime
}

type StatCell struct {
	Class string // hm0 = no play, hmv1..4 / hma1..4 = intensity with dominant hue, hmx = future
	Title string // e.g. "Mon 2 Jan 2026 — video 1h 20m · audio 45m"
}

type StatWeek struct {
	Cells [7]StatCell // Monday..Sunday
	Month string      // month label, set on the first week whose Monday enters a new month
}

type StatsTotals struct {
	TodayVideo, TodayAudio int64
	WeekVideo, WeekAudio   int64
	MonthVideo, MonthAudio int64
	AllVideo, AllAudio     int64
}

type StatsPage struct {
	ActiveTab  string
	IsAdmin    bool
	Weeks      []StatWeek
	HasPlay    bool // any nonzero day in the chart window
	Totals     StatsTotals
	TopItems   []PlaylistItem
	RecentDone []RecentItem
	TopFolders []FolderStat
}

type FolderStat struct {
	Folder    string
	MediaType string
	Seconds   int64
	Pct       int // bar width as % of the largest folder shown
}

type FavoritesPage struct {
	ActiveTab string
	IsAdmin   bool
	Items     []FavoriteItem
	Tracks    []PlaylistItem
}

type PathRow struct {
	ID           int64
	Path         string
	Enabled      bool
	SizeGB       float64
	GrantedUsers []GrantedUserRow
}

type SettingsPage struct {
	ActiveTab string
	IsAdmin   bool
	Paths     []PathRow
	PathError string
	// Audio resume threshold in minutes: the user's own value ("" = not set,
	// using the default) and the server default shown as the placeholder.
	AudioResumeMin        string
	AudioResumeDefaultMin string
}

type LoginPage struct {
	Error string
	Next  string
}

type UsersPage struct {
	ActiveTab  string
	IsAdmin    bool
	Users      []UserRow
	CurrentUID int64
	Error      string
}

type UserRow struct {
	ID        int64
	Username  string
	CreatedAt string
}

type TrashPage struct {
	ActiveTab string
	IsAdmin   bool
	Items     []TrashItemRow
	Error     string
}

type TrashItemRow struct {
	ID           int64
	Name         string
	OriginalPath string
	IsFolder     bool
	DeletedAt    string
}

type DuplicatesPage struct {
	ActiveTab string
	IsAdmin   bool
}

type UsageRow struct {
	Page, Control                    string
	D7, D30, D90, Phone30, Desktop30 int64
	LastUsed                         string // YYYY-MM-DD, "" if never pressed
}

type UsageGroup struct {
	Page    string
	Rows    []UsageRow
	Total30 int64
}

type UsagePage struct {
	ActiveTab string
	IsAdmin   bool
	Groups    []UsageGroup
}
