package site

import (
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/jobcategoryenum"
)

// Path is where the public job pages live; the web server sends it here (deploy/Caddyfile, web/vite.config.ts).
const Path = "/job-openings"

const (
	freshers = "FRESHERS"
	remote   = "REMOTE"
	engineer = "SOFTWARE_ENGINEER"
)

// workNames are the kinds of work as people search for them. "… jobs" follows each.
var workNames = map[string]string{
	engineer:                              "Software engineer",
	string(jobcategoryenum.BACKEND):       "Backend developer",
	string(jobcategoryenum.FRONTEND):      "Frontend developer",
	string(jobcategoryenum.FULL_STACK):    "Full stack developer",
	string(jobcategoryenum.MOBILE):        "Mobile app developer",
	string(jobcategoryenum.DEVOPS):        "DevOps and cloud",
	string(jobcategoryenum.QA):            "QA and testing",
	string(jobcategoryenum.SECURITY):      "Cybersecurity",
	string(jobcategoryenum.EMBEDDED):      "Embedded systems",
	string(jobcategoryenum.GAME_DEV):      "Game developer",
	string(jobcategoryenum.IT_SUPPORT):    "IT support",
	string(jobcategoryenum.NETWORKING):    "Network engineer",
	string(jobcategoryenum.ERP_CRM):       "ERP and CRM",
	string(jobcategoryenum.DATA):          "Data engineer",
	string(jobcategoryenum.ML):            "Machine learning and AI",
	string(jobcategoryenum.ANALYTICS):     "Data and business analyst",
	string(jobcategoryenum.HARDWARE):      "Electronics and chip design",
	string(jobcategoryenum.ELECTRICAL):    "Electrical engineer",
	string(jobcategoryenum.MECHANICAL):    "Mechanical engineer",
	string(jobcategoryenum.CIVIL):         "Civil engineer",
	string(jobcategoryenum.CHEMICAL):      "Chemical engineer",
	string(jobcategoryenum.MANUFACTURING): "Manufacturing and quality",
	string(jobcategoryenum.FIELD_SERVICE): "Field service",
	string(jobcategoryenum.PRODUCT):       "Product manager",
	string(jobcategoryenum.SALES):         "Sales",
	string(jobcategoryenum.SOLUTIONS):     "Solutions and pre-sales",
	string(jobcategoryenum.MARKETING):     "Marketing",
	string(jobcategoryenum.SUPPORT):       "Customer support",
	string(jobcategoryenum.OPERATIONS):    "Operations",
	string(jobcategoryenum.FINANCE):       "Finance and accounting",
	string(jobcategoryenum.BANKING):       "Banking and insurance",
	string(jobcategoryenum.HR):            "HR and recruiter",
	string(jobcategoryenum.LEGAL):         "Legal and compliance",
	string(jobcategoryenum.CONSULTING):    "Consulting",
	string(jobcategoryenum.ADMIN):         "Office admin",
	string(jobcategoryenum.DESIGN):        "Design",
	string(jobcategoryenum.CONTENT):       "Content writer",
	string(jobcategoryenum.MEDIA):         "Media and production",
	string(jobcategoryenum.HEALTHCARE):    "Healthcare",
	string(jobcategoryenum.PHARMA):        "Pharma",
	string(jobcategoryenum.SCIENCE):       "Research and science",
	string(jobcategoryenum.EDUCATION):     "Teaching and training",
	string(jobcategoryenum.HOSPITALITY):   "Hospitality",
	string(jobcategoryenum.RETAIL):        "Retail",
}

// skillGroups are the groups of the skill list whose names people search jobs by; skillExtras are single ones of other
// groups, and skillsLeftOut are too general to be a page ("Statistics jobs" would list half the board).
var (
	skillGroups = map[string]bool{
		"Language": true, "Backend": true, "Frontend": true, "Mobile": true, "Database": true, "Cloud": true, "DevOps": true,
		"Messaging": true, "Data": true, "Analytics": true, "ML": true, "Testing": true,
	}
	skillExtras   = map[string]bool{"Salesforce": true, "SAP": true, "Tally": true, "Figma": true, "SEO": true, "Digital Marketing": true}
	skillsLeftOut = map[string]bool{
		"C": true, "Excel": true, "Google Sheets": true, "Statistics": true, "Data Analysis": true, "Data Visualization": true, "CI/CD": true,
		"Event-Driven Architecture": true, "Message Queues": true, "REST APIs": true, "Microservices": true, "Git": true, "Linux": true,
		"Observability": true, "Networking": true, "Bash": true, "Algorithms": true, "Data Structures": true, "System Design": true,
		"Design Patterns": true, "OOP": true, "Multithreading": true, "Unit Testing": true, "Integration Testing": true,
		"HTML": true, "CSS": true,
		"Machine Learning": true, // its kind of work has a page
		// words that also mean something else, or a part of a skill with a page
		"Echo": true, "Make": true, "Express": true, "Spring": true, "OAuth": true, "WebSockets": true, "Serverless": true, "Postman": true,
		"Forecasting": true, "Database Design": true, "Vector Databases": true, "Amazon S3": true, "Amazon EC2": true, "Amazon ECS": true,
		"Amazon EKS": true, "Amazon RDS": true, "Amazon SQS": true, "Amazon SNS": true, "Google Pub/Sub": true, "OpenAI API": true,
	}
)

// otherNames are older city names people still search by.
var otherNames = map[string]string{
	"bengaluru": "Bangalore", "gurugram": "Gurgaon", "mysuru": "Mysore", "thiruvananthapuram": "Trivandrum", "vadodara": "Baroda",
	"visakhapatnam": "Vizag", "mangaluru": "Mangalore",
}
