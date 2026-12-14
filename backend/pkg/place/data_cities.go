package place

// cityGroup is the cities of one country outside India. Each city is its names, "|"-separated; the first is its usual
// name and gives its key ("New York" → "new-york").
type cityGroup struct {
	country string
	cities  []string
}

// worldCityTable lists the cities outside India that job strings name, grouped by country.
var worldCityTable = []cityGroup{
	// United States
	{"US", []string{
		"San Francisco|SF|San Francisco Bay Area|SF Bay Area|Bay Area|Silicon Valley|South San Francisco|SFO",
		"New York|New York City|NYC|Manhattan|Brooklyn|Queens|Bronx", "Seattle", "Austin", "Boston", "Chicago", "Denver",
		"Boulder", "Los Angeles|LA Metro|Santa Monica|Culver City|Playa Vista|Venice Beach", "San Diego", "San Mateo",
		"Palo Alto", "Mountain View", "Sunnyvale", "Menlo Park", "Redwood City", "Santa Clara", "San Jose", "Cupertino",
		"Foster City", "Oakland", "Berkeley", "Emeryville", "Pleasanton", "Fremont", "Milpitas", "San Bruno", "Burlingame",
		"Walnut Creek", "Irvine", "Sacramento", "Pasadena", "Bellevue", "Redmond", "Kirkland", "Tacoma", "Spokane",
		"Washington DC|Washington D.C|Washington, DC|Washington, D.C", "Arlington", "Reston", "McLean", "Herndon",
		"Richmond", "Baltimore", "Bethesda", "Philadelphia|Philly", "Pittsburgh", "Atlanta", "Miami", "Tampa", "Orlando",
		"Jacksonville", "Fort Lauderdale", "Dallas", "Houston", "San Antonio", "Fort Worth", "Plano", "Irving", "Phoenix",
		"Tempe", "Scottsdale", "Chandler", "Salt Lake City", "Lehi", "Provo", "Draper", "Las Vegas", "Portland",
		"Minneapolis", "St Paul|Saint Paul", "Detroit", "Ann Arbor", "Columbus", "Cleveland", "Cincinnati", "Indianapolis",
		"Milwaukee", "Madison", "St Louis|Saint Louis", "Kansas City", "Des Moines", "Omaha", "Nashville", "Memphis",
		"Louisville", "Charlotte", "Raleigh", "Durham", "Research Triangle|Research Triangle Park|RTP", "Cary",
		"New Orleans", "Cambridge MA", "Somerville", "Waltham", "Burlington MA", "Hartford", "Stamford", "New Haven",
		"Providence", "Newark", "Jersey City", "Hoboken", "Princeton", "Lyndhurst", "Albany", "Buffalo", "Rochester",
		"Honolulu", "Anchorage", "Boise", "Albuquerque", "Oklahoma City", "Tulsa", "Birmingham AL", "Huntsville",
		"Little Rock", "Charleston", "Greenville", "Savannah", "El Segundo", "Long Beach", "Sherman Oaks",
		"Woodland Hills", "Torrance", "Carlsbad",
	}},
	// Canada
	{"CA", []string{
		"Toronto|Greater Toronto Area|GTA", "Vancouver", "Montreal|Montréal", "Ottawa", "Calgary", "Edmonton",
		"Waterloo|Kitchener", "Winnipeg", "Halifax", "Quebec City", "Mississauga", "Markham", "Burnaby", "Victoria BC",
	}},
	// Latin America
	{"MX", []string{
		"Mexico City|Ciudad de México|CDMX", "Guadalajara", "Monterrey", "Tijuana",
	}},
	{"BR", []string{
		"São Paulo|Sao Paulo", "Rio de Janeiro", "Belo Horizonte", "Curitiba", "Florianópolis|Florianopolis",
		"Porto Alegre", "Campinas", "Recife",
	}},
	{"AR", []string{
		"Buenos Aires", "Córdoba|Cordoba",
	}},
	{"CO", []string{
		"Bogotá|Bogota", "Medellín|Medellin", "Cali",
	}},
	{"CL", []string{
		"Santiago",
	}},
	{"PE", []string{
		"Lima",
	}},
	{"UY", []string{
		"Montevideo",
	}},
	{"CR", []string{
		"San José CR",
	}},
	{"EC", []string{
		"Quito",
	}},
	{"GT", []string{
		"Guatemala City",
	}},
	{"PA", []string{
		"Panama City",
	}},
	// United Kingdom and Ireland
	{"GB", []string{
		"London|Greater London|City of London|City of London Corporation", "Manchester", "Edinburgh", "Glasgow", "Cardiff",
		"Bristol", "Leeds", "Birmingham", "Cambridge", "Oxford", "Belfast", "Liverpool", "Newcastle", "Sheffield",
		"Nottingham", "Reading UK", "Brighton", "Milton Keynes", "Aberdeen", "Southampton", "Bath UK",
	}},
	{"IE", []string{
		"Dublin", "Cork", "Galway", "Limerick",
	}},
	// Europe
	{"DE", []string{
		"Berlin", "Munich|München|Muenchen", "Hamburg", "Frankfurt|Frankfurt am Main", "Cologne|Köln",
		"Düsseldorf|Dusseldorf", "Stuttgart", "Leipzig", "Dresden", "Nuremberg|Nürnberg", "Karlsruhe", "Heidelberg",
		"Bonn", "Hanover|Hannover",
	}},
	{"NL", []string{
		"Amsterdam", "Rotterdam", "The Hague|Den Haag", "Utrecht", "Eindhoven",
	}},
	{"FR", []string{
		"Paris", "Lyon", "Marseille", "Toulouse", "Nantes", "Lille", "Bordeaux", "Sophia Antipolis", "Grenoble",
	}},
	{"ES", []string{
		"Madrid", "Barcelona", "Valencia", "Seville|Sevilla", "Málaga|Malaga", "Bilbao",
	}},
	{"PT", []string{
		"Lisbon|Lisboa", "Porto", "Braga",
	}},
	{"IT", []string{
		"Milan|Milano", "Rome|Roma", "Turin|Torino", "Bologna", "Florence|Firenze", "Naples|Napoli",
	}},
	{"CH", []string{
		"Zurich|Zürich", "Geneva|Genève", "Basel", "Lausanne", "Bern", "Zug",
	}},
	{"AT", []string{
		"Vienna|Wien", "Graz", "Linz",
	}},
	{"BE", []string{
		"Brussels|Bruxelles", "Antwerp", "Ghent",
	}},
	{"LU", []string{
		"Luxembourg City",
	}},
	{"DK", []string{
		"Copenhagen|København", "Aarhus",
	}},
	{"SE", []string{
		"Stockholm", "Gothenburg|Göteborg", "Malmö|Malmo",
	}},
	{"NO", []string{
		"Oslo", "Bergen",
	}},
	{"FI", []string{
		"Helsinki", "Espoo", "Tampere",
	}},
	{"IS", []string{
		"Reykjavik",
	}},
	{"EE", []string{
		"Tallinn",
	}},
	{"LV", []string{
		"Riga",
	}},
	{"LT", []string{
		"Vilnius", "Kaunas",
	}},
	{"PL", []string{
		"Warsaw|Warszawa", "Kraków|Krakow|Cracow", "Wrocław|Wroclaw", "Gdańsk|Gdansk", "Poznań|Poznan", "Łódź|Lodz",
		"Katowice",
	}},
	{"CZ", []string{
		"Prague|Praha", "Brno",
	}},
	{"SK", []string{
		"Bratislava",
	}},
	{"HU", []string{
		"Budapest",
	}},
	{"RO", []string{
		"Bucharest|București", "Cluj-Napoca|Cluj", "Iași|Iasi",
	}},
	{"BG", []string{
		"Sofia", "Plovdiv",
	}},
	{"RS", []string{
		"Belgrade|Beograd", "Novi Sad",
	}},
	{"HR", []string{
		"Zagreb",
	}},
	{"SI", []string{
		"Ljubljana",
	}},
	{"GR", []string{
		"Athens", "Thessaloniki",
	}},
	{"CY", []string{
		"Limassol", "Nicosia",
	}},
	{"MT", []string{
		"Valletta",
	}},
	{"UA", []string{
		"Kyiv|Kiev", "Lviv", "Kharkiv",
	}},
	{"TR", []string{
		"Istanbul", "Ankara",
	}},
	{"AM", []string{
		"Yerevan",
	}},
	{"GE", []string{
		"Tbilisi",
	}},
	{"RU", []string{
		"Moscow",
	}},
	{"MD", []string{
		"Chișinău|Chisinau",
	}},
	// Middle East and Africa
	{"IL", []string{
		"Tel Aviv|Tel Aviv-Yafo|Tel Aviv Yafo", "Jerusalem", "Haifa", "Herzliya",
	}},
	{"AE", []string{
		"Dubai", "Abu Dhabi", "Sharjah",
	}},
	{"SA", []string{
		"Riyadh", "Jeddah",
	}},
	{"QA", []string{
		"Doha",
	}},
	{"KW", []string{
		"Kuwait City",
	}},
	{"BH", []string{
		"Manama",
	}},
	{"OM", []string{
		"Muscat",
	}},
	{"JO", []string{
		"Amman",
	}},
	{"EG", []string{
		"Cairo",
	}},
	{"MA", []string{
		"Casablanca",
	}},
	{"ZA", []string{
		"Cape Town", "Johannesburg", "Durban",
	}},
	{"KE", []string{
		"Nairobi",
	}},
	{"NG", []string{
		"Lagos", "Abuja",
	}},
	{"GH", []string{
		"Accra",
	}},
	{"RW", []string{
		"Kigali",
	}},
	{"ET", []string{
		"Addis Ababa",
	}},
	// Asia Pacific
	{"JP", []string{
		"Tokyo", "Osaka", "Yokohama", "Kyoto", "Fukuoka",
	}},
	{"KR", []string{
		"Seoul", "Busan", "Pangyo",
	}},
	{"CN", []string{
		"Shanghai", "Beijing", "Shenzhen", "Guangzhou", "Hangzhou", "Chengdu", "Suzhou", "Nanjing", "Wuhan", "Xi'an|Xian",
	}},
	{"TW", []string{
		"Taipei", "Hsinchu",
	}},
	{"TH", []string{
		"Bangkok",
	}},
	{"ID", []string{
		"Jakarta", "Bali",
	}},
	{"PH", []string{
		"Manila", "Makati", "Taguig", "Quezon City", "Cebu", "Pasig",
	}},
	{"MY", []string{
		"Kuala Lumpur", "Penang", "Petaling Jaya", "Cyberjaya",
	}},
	{"VN", []string{
		"Ho Chi Minh City|Ho Chi Minh|Saigon|HCMC", "Hanoi|Ha Noi", "Da Nang",
	}},
	{"PK", []string{
		"Karachi", "Lahore", "Islamabad",
	}},
	{"BD", []string{
		"Dhaka",
	}},
	{"LK", []string{
		"Colombo",
	}},
	{"NP", []string{
		"Kathmandu",
	}},
	{"AU", []string{
		"Sydney", "Melbourne", "Brisbane", "Perth", "Adelaide", "Canberra", "Gold Coast",
	}},
	{"NZ", []string{
		"Auckland", "Wellington", "Christchurch",
	}},
}

// weakCities share their name with a city in another country ("Dublin, CA", "London, Ontario", "Cambridge, MA",
// "Perth, Scotland"): they count only when the string names no other country.
var weakCities = map[string]bool{
	"dublin": true, "london": true, "cambridge": true, "birmingham": true, "perth": true, "richmond": true,
	"valencia": true, "athens": true, "manchester": true, "durham": true, "portland": true, "arlington": true,
	"santiago": true, "cordoba": true, "waterloo": true, "columbus": true, "cary": true, "greenville": true,
	"charleston": true, "newcastle": true, "bali": true, "cali": true, "albany": true, "rochester": true,
	"madison": true, "lima": true, "victoria-bc": true, "bern": true, "porto": true, "zug": true,
}
