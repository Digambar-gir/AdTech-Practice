package main

import (
	"encoding/json"
	"fmt"
)

// ----- OpenRTB Core Structs -----

type BidRequest struct {
	ID     string `json:"id"`
	AT     int    `json:"at"`
	TMax   int    `json:"tmax"`
	Imp    []Imp  `json:"imp"`
	Site   Site   `json:"site"`
	Device Device `json:"device"`
	User   User   `json:"user"`
}

// Impression Object
type Imp struct {
	ID       string  `json:"id"`
	BidFloor float64 `json:"bidfloor"`
	Video    *Video  `json:"video,omitempty"`
}

// Video Object
type Video struct {
	W              int      `json:"w"`
	H              int      `json:"h"`
	Pos            int      `json:"pos"`
	StartDelay     int      `json:"startdelay"`
	MinDuration    int      `json:"minduration"`
	MaxDuration    int      `json:"maxduration"`
	MaxExtended    int      `json:"maxextended"`
	MinBitrate     int      `json:"minbitrate"`
	MaxBitrate     int      `json:"maxbitrate"`
	API            []int    `json:"api"`
	Protocols      []int    `json:"protocols"`
	MIMEs          []string `json:"mimes"`
	Linearity      int      `json:"linearity"`
	BoxingAllowed  int      `json:"boxingallowed"`
	PlaybackMethod []int    `json:"playbackmethod"`
	Delivery       []int    `json:"delivery"`
	BAttr          []int    `json:"battr"`
	CompanionAd    []Banner `json:"companionad"`
	CompanionType  []int    `json:"companiontype"`
}

// Banner Object (used inside companionad)
type Banner struct {
	ID     string `json:"id"`
	W      int    `json:"w"`
	H      int    `json:"h"`
	Pos    int    `json:"pos"`
	BAttr  []int  `json:"battr"`
	ExpDir []int  `json:"expdir,omitempty"`
}

// Site Object
type Site struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Domain        string    `json:"domain"`
	Cat           []string  `json:"cat"`
	Page          string    `json:"page"`
	Ref           string    `json:"ref"`
	PrivacyPolicy int       `json:"privacypolicy"`
	Publisher     Publisher `json:"publisher"`
	Content       Content   `json:"content"`
}

// Publisher Object
type Publisher struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Content Object
type Content struct {
	ID       string   `json:"id"`
	Series   string   `json:"series"`
	Season   string   `json:"season"`
	Episode  int      `json:"episode"`
	Title    string   `json:"title"`
	Cat      []string `json:"cat"`
	Keywords string   `json:"keywords"`
}

// Device Object
type Device struct {
	IP       string `json:"ip"`
	UA       string `json:"ua"`
	OS       string `json:"os"`
	FlashVer string `json:"flashver"`
	JS       int    `json:"js"`
}

// User Object
type User struct {
	ID       string  `json:"id"`
	BuyerUID string  `json:"buyeruid"`
	Data     []UData `json:"data"`
}

// Data Provider Object
type UData struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Segment []Segment `json:"segment"`
}

// Segment Object
type Segment struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ----- Main Example -----

func main() {
	jsonStr := []byte(`
{
  "id": "1234567893",
  "at": 2,
  "tmax": 120,
  "imp": [
    {
      "id": "1",
      "bidfloor": 0.03,
      "video": {
        "w": 640,
        "h": 480,
        "pos": 1,
        "startdelay": 0,
        "minduration": 5,
        "maxduration": 30,
        "maxextended": 30,
        "minbitrate": 300,
        "maxbitrate": 1500,
        "api": [1,2],
        "protocols": [2,3],
        "mimes": ["video/x-flv","video/mp4","application/x-shockwave-flash","application/javascript"],
        "linearity": 1,
        "boxingallowed": 1,
        "playbackmethod": [1,3],
        "delivery": [2],
        "battr": [13,14],
        "companionad": [
          {
            "id": "1234567893-1",
            "w": 300,
            "h": 250,
            "pos": 1,
            "battr": [13,14],
            "expdir": [2,4]
          },
          {
            "id": "1234567893-2",
            "w": 728,
            "h": 90,
            "pos": 1,
            "battr": [13,14]
          }
        ],
        "companiontype": [1,2]
      }
    }
  ],
  "site": {
    "id": "1345135123",
    "name": "Site ABCD",
    "domain": "siteabcd.com",
    "cat": ["IAB2-1","IAB2-2"],
    "page": "http://siteabcd.com/page.htm",
    "ref": "http://referringsite.com/referringpage.htm",
    "privacypolicy": 1,
    "publisher": {
      "id": "pub12345",
      "name": "Publisher A"
    },
    "content": {
      "id": "1234567",
      "series": "All About Cars",
      "season": "2",
      "episode": 23,
      "title": "Car Show",
      "cat": ["IAB2-2"],
      "keywords": "keyword-a,keyword-b,keyword-c"
    }
  },
  "device": {
    "ip": "64.124.253.1",
    "ua": "Mozilla/5.0 (Macintosh; U; Intel Mac OS X 10.6; en-US; rv:1.9.2.16)Gecko/20110319 Firefox/3.6.16",
    "os": "OS X",
    "flashver": "10.1",
    "js": 1
  },
  "user": {
    "id": "456789876567897654678987656789",
    "buyeruid": "545678765467876567898765678987654",
    "data": [
      {
        "id": "6",
        "name": "Data Provider 1",
        "segment": [
          {"id": "12341318394918","name": "auto intenders"},
          {"id": "1234131839491234","name": "auto enthusiasts"}
        ]
      }
    ]
  }
}`)

	var req BidRequest
	err := json.Unmarshal(jsonStr, &req)
	if err != nil {
		panic(err)
	}

	// Print summary
	fmt.Println("Bid Request ID:", req.ID)
	fmt.Println("Impression Count:", len(req.Imp))
	fmt.Println("Video Width:", req.Imp[0].Video.W)
	fmt.Println("Site Name:", req.Site.Name)
	fmt.Println("User ID:", req.User.ID)
	fmt.Println("Bid request:", req)

}
