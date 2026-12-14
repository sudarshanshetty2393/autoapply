package skills

// implies: a skill that can't be used without another counts as that one too. A resume showing Spring Boot covers a
// job asking for Java; one showing AWS Lambda covers AWS. Only one direction: knowing Java doesn't mean Spring Boot.
var implies = map[string][]string{
	// languages behind frameworks
	"Spring Boot": {"Java", "Spring"}, "Spring": {"Java"}, "Hibernate": {"Java"}, "Quarkus": {"Java"},
	"Micronaut": {"Java"}, "Vert.x": {"Java"}, "JUnit": {"Java"}, "Mockito": {"Java"}, "TestNG": {"Java"},
	"Maven": {"Java"}, "Apache Tomcat": {"Java"}, "Ktor": {"Kotlin"}, "Jetpack Compose": {"Kotlin", "Android"},
	"Django": {"Python"}, "Flask": {"Python"}, "FastAPI": {"Python"}, "Celery": {"Python"}, "Pandas": {"Python"},
	"NumPy": {"Python"}, "Pytest": {"Python"}, "scikit-learn": {"Python", "Machine Learning"},
	"Gin": {"Go"}, "Echo": {"Go"}, "Fiber": {"Go"},
	"Node.js": {"JavaScript"}, "Express": {"Node.js", "JavaScript"}, "NestJS": {"Node.js", "TypeScript"},
	"React": {"JavaScript"}, "Next.js": {"React", "JavaScript"}, "Redux": {"React", "JavaScript"},
	"React Query": {"React"}, "React Native": {"React", "JavaScript"}, "React Testing Library": {"React"},
	"Angular": {"TypeScript", "JavaScript"}, "Vue.js": {"JavaScript"}, "Svelte": {"JavaScript"}, "jQuery": {"JavaScript"},
	"TypeScript": {"JavaScript"}, "Jest": {"JavaScript"}, "Cypress": {"JavaScript"}, "Three.js": {"JavaScript"},
	"D3.js": {"JavaScript"}, "Ruby on Rails": {"Ruby"}, "Laravel": {"PHP"}, ".NET": {"C#"}, "Xamarin": {"C#"},
	"Phoenix": {"Elixir"}, "Flutter": {"Dart"}, "SwiftUI": {"Swift", "iOS"}, "Sass": {"CSS"}, "Tailwind CSS": {"CSS"},
	"Bootstrap": {"CSS"},
	// databases and SQL
	"PostgreSQL": {"SQL"}, "MySQL": {"SQL"}, "MariaDB": {"SQL"}, "Oracle Database": {"SQL"}, "SQL Server": {"SQL"},
	"SQLite": {"SQL"}, "PL/SQL": {"SQL"}, "CockroachDB": {"SQL"}, "BigQuery": {"SQL"}, "Snowflake": {"SQL"},
	"Redshift": {"SQL"}, "MongoDB": {"NoSQL"}, "Cassandra": {"NoSQL"}, "DynamoDB": {"NoSQL", "AWS"},
	"Couchbase": {"NoSQL"}, "ScyllaDB": {"NoSQL"},
	// clouds
	"AWS Lambda": {"AWS", "Serverless"}, "Amazon S3": {"AWS"}, "Amazon EC2": {"AWS"}, "Amazon ECS": {"AWS", "Docker"},
	"Amazon EKS": {"AWS", "Kubernetes"}, "Amazon RDS": {"AWS"}, "Amazon SQS": {"AWS", "Message Queues"},
	"Amazon SNS": {"AWS"}, "CloudFormation": {"AWS"}, "Amazon Kinesis": {"AWS"},
	"Google Kubernetes Engine": {"GCP", "Kubernetes"}, "Cloud Run": {"GCP"}, "Cloud Functions": {"GCP", "Serverless"},
	"Google Pub/Sub": {"GCP", "Message Queues"},
	// devops
	"Kubernetes": {"Docker"}, "Helm": {"Kubernetes"}, "Argo CD": {"Kubernetes", "CI/CD"}, "Jenkins": {"CI/CD"},
	"GitHub Actions": {"CI/CD"}, "GitLab CI": {"CI/CD"}, "CircleCI": {"CI/CD"},
	// messaging and data
	"Kafka": {"Message Queues", "Event-Driven Architecture"}, "RabbitMQ": {"Message Queues"},
	"ActiveMQ": {"Message Queues"}, "NATS": {"Message Queues"}, "Apache Pulsar": {"Message Queues"},
	"Databricks": {"Apache Spark"}, "dbt": {"SQL", "ETL"}, "Apache Airflow": {"ETL"},
	// AI
	"TensorFlow": {"Deep Learning", "Machine Learning"}, "PyTorch": {"Deep Learning", "Machine Learning"},
	"Keras": {"Deep Learning", "Machine Learning"}, "Deep Learning": {"Machine Learning"},
	"XGBoost": {"Machine Learning"}, "LangChain": {"LLM", "Generative AI"}, "RAG": {"LLM", "Generative AI"},
	"OpenAI API": {"LLM", "Generative AI"}, "Hugging Face": {"Machine Learning"}, "LLM": {"Generative AI"},
	"OpenCV": {"Computer Vision"},
	// business tools
	"Salesforce": {"CRM"}, "HubSpot": {"CRM"}, "Zoho CRM": {"CRM"}, "Power BI": {"Data Visualization"},
	"Tableau": {"Data Visualization"}, "Looker": {"Data Visualization"}, "Google Ads": {"SEM", "Performance Marketing"},
	"Meta Ads": {"Performance Marketing"}, "Tally": {"Accounting"}, "QuickBooks": {"Accounting"},
	"Zoho Books": {"Accounting"},
}

// Implied returns the skills that having skill also covers, following chains (Next.js → React → JavaScript),
// without the skill itself. Names are the dictionary's.
func Implied(skill string) []string {
	var out []string
	seen := map[string]bool{skill: true}
	queue := []string{skill}
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		for _, s := range implies[next] {
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
				queue = append(queue, s)
			}
		}
	}

	return out
}

// WithImplied returns the skills plus every skill they imply, each once, in order.
func WithImplied(list []string) []string {
	out := make([]string, 0, len(list))
	seen := map[string]bool{}
	for _, s := range list {
		for _, x := range append([]string{s}, Implied(s)...) {
			if !seen[x] {
				seen[x] = true
				out = append(out, x)
			}
		}
	}

	return out
}
