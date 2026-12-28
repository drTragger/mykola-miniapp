package qbittorrent

type Torrent struct {
	Hash        string  `json:"hash"`
	Name        string  `json:"name"`
	State       string  `json:"state"`
	Progress    float64 `json:"progress"`
	Size        int64   `json:"size"`
	TotalSize   int64   `json:"totalSize"`
	Downloaded  int64   `json:"downloaded"`
	Uploaded    int64   `json:"uploaded"`
	DlSpeed     int64   `json:"dlSpeed"`
	UpSpeed     int64   `json:"upSpeed"`
	Eta         int64   `json:"eta"`
	NumSeeds    int64   `json:"numSeeds"`
	NumLeechs   int64   `json:"numLeechs"`
	Ratio       float64 `json:"ratio"`
	Category    string  `json:"category"`
	SavePath    string  `json:"savePath"`
	AddedOn     int64   `json:"addedOn"`
	CompletedOn int64   `json:"completedOn"`
	ContentPath string  `json:"contentPath"`
}

type Peer struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"countryCode"`
	IP          string  `json:"ip"`
	Port        int     `json:"port"`
	Connection  string  `json:"connection"`
	Flags       string  `json:"flags"`
	Client      string  `json:"client"`
	Progress    float64 `json:"progress"`
	DLRate      int64   `json:"dlRate"`
	ULRate      int64   `json:"ulRate"`
	Downloaded  int64   `json:"downloaded"`
	Uploaded    int64   `json:"uploaded"`
	Relevance   float64 `json:"relevance"`
	Files       string  `json:"files"`
}

type Preferences struct {
	Interface    string `json:"current_network_interface"`
	WebUIAddress string `json:"web_ui_address"`
	WebUIPort    int    `json:"web_ui_port"`
}

// The api types mirror Torrent and Peer field by field, with the names qBittorrent uses.

type apiTorrent struct {
	Hash        string  `json:"hash"`
	Name        string  `json:"name"`
	State       string  `json:"state"`
	Progress    float64 `json:"progress"`
	Size        int64   `json:"size"`
	TotalSize   int64   `json:"total_size"`
	Downloaded  int64   `json:"downloaded"`
	Uploaded    int64   `json:"uploaded"`
	DlSpeed     int64   `json:"dlspeed"`
	UpSpeed     int64   `json:"upspeed"`
	Eta         int64   `json:"eta"`
	NumSeeds    int64   `json:"num_seeds"`
	NumLeechs   int64   `json:"num_leechs"`
	Ratio       float64 `json:"ratio"`
	Category    string  `json:"category"`
	SavePath    string  `json:"save_path"`
	AddedOn     int64   `json:"added_on"`
	CompletedOn int64   `json:"completion_on"`
	ContentPath string  `json:"content_path"`
}

type apiPeer struct {
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	IP          string  `json:"ip"`
	Port        int     `json:"port"`
	Connection  string  `json:"connection"`
	Flags       string  `json:"flags"`
	Client      string  `json:"client"`
	Progress    float64 `json:"progress"`
	DLRate      int64   `json:"dl_speed"`
	ULRate      int64   `json:"up_speed"`
	Downloaded  int64   `json:"downloaded"`
	Uploaded    int64   `json:"uploaded"`
	Relevance   float64 `json:"relevance"`
	Files       string  `json:"files"`
}
