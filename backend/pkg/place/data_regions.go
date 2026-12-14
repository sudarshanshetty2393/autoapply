package place

// Regions a remote job can be limited to.
const (
	RegionAPAC         = "APAC"
	RegionEMEA         = "EMEA"
	RegionEurope       = "EUROPE"
	RegionAmericas     = "AMERICAS"
	RegionNorthAmerica = "NORTH_AMERICA"
	RegionLatAm        = "LATAM"
	RegionMiddleEast   = "MIDDLE_EAST"
	RegionAsia         = "ASIA"
)

// regionsWithIndia are the regions India belongs to.
var regionsWithIndia = map[string]bool{RegionAPAC: true, RegionAsia: true}

// regionNames maps each region to the names job strings give it ("|"-separated). Africa is read as EMEA and Oceania
// as APAC, the nearest regions on the list.
var regionNames = map[string]string{
	RegionAPAC:         "APAC|Asia Pacific|Asia-Pacific|Asia Pac|APJ|APJC|Oceania",
	RegionEMEA:         "EMEA|Europe Middle East and Africa|Europe, Middle East and Africa|Africa",
	RegionEurope:       "Europe|EU|European Union|Western Europe|Eastern Europe|Central Europe|CEE|Nordics|DACH|Benelux|Schengen",
	RegionAmericas:     "Americas|AMER|The Americas",
	RegionNorthAmerica: "North America|NAMER|NORAM|NA region",
	RegionLatAm:        "LATAM|LatAm|Latin America|South America|Central America",
	RegionMiddleEast:   "Middle East|MENA|GCC|Gulf Region",
	RegionAsia:         "Asia|South Asia|Southeast Asia|South East Asia|SEA region|East Asia",
}

// regionCodesAlone are capitalised codes that name a region only when nothing else in the string names a country
// ("NA" is North America, but "NA, MH, India" is "not available").
var regionCodesAlone = map[string]string{"NA": RegionNorthAmerica}

// remoteWords say the job can be done away from an office.
var remoteWords = []string{
	"Remote", "Remotely", "Fully Remote", "Remote First", "Remote Friendly", "Work from Home",
	"WFH", "WFA", "Home Based", "Homebased", "Home Office", "Distributed", "Virtual", "Telecommute", "Telework",
}

// anywhereWords say a remote job is open worldwide.
var anywhereWords = []string{
	"Anywhere", "Worldwide", "Global", "Globally", "Anywhere in the World", "Work From Anywhere", "Location Independent",
}
