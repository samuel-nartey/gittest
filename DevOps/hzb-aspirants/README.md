# HiAzubi Aspirants Service

HiAzubi Aspirants Service - Handles aspirant data and job matching

## Overview

This service is part of the HiAzubi microservices architecture and handles aspirant profile management, job matching algorithms, and recommendation systems. It processes user profiles, matches them with relevant job opportunities, and provides personalized recommendations.

## Features

- **User Profile Management**: Create, update, and manage aspirant profiles
- **Job Matching**: Advanced algorithms to match users with relevant job opportunities
- **Recommendation Engine**: AI-powered job recommendations based on user preferences and skills
- **CV Processing**: Extract and analyze CV content for better matching
- **Asynchronous Processing**: RabbitMQ-based message processing for scalability
- **MongoDB Integration**: Persistent storage for user data and job matches

## Prerequisites

- Python 3.8+
- RabbitMQ
- MongoDB
- OpenAI API Key (for job scoring)
- Required Python packages (see requirements.txt)

## Installation

1. **Clone the repository**:
   ```bash
   git clone https://github.com/gi-azubi/hzb-aspirants.git
   cd hzb-aspirants
   ```

2. **Create a virtual environment**:
   ```bash
   python -m venv venv
   source venv/bin/activate  # On Windows: venv\Scripts\activate
   ```

3. **Install dependencies**:
   ```bash
   pip install -r requirements.txt
   ```

## Configuration

1. **Copy the settings template**:
   ```bash
   cp settings.py.example settings.py
   ```

2. **Configure environment variables**:
   ```python
   # RabbitMQ Configuration
   RMQ_USER = "your_rabbitmq_user"
   RMQ_PASSWORD = "your_rabbitmq_password"
   RMQ_HOST = "your_rabbitmq_host"
   RMQ_PORT = 5672
   RMQ_VHOST = "/your_vhost"
   
   # MongoDB Configuration
   MONGO_URI = "mongodb://user:password@host:port/database"
   DB_NAME = "your_database_name"
   
   # OpenAI Configuration
   OPENAI_API_KEY = "your_openai_api_key"
   
   # Queue Configuration
   QUEUE_NAME = "aspirants"
   EXCHANGE_NAME = "ASPIRANTS"
   ROUTING_KEY = "aspirants"
   ```

## Usage

### Running the Consumer

Start the message consumer to process incoming requests:

```bash
python asyncio_consumer.py
```

### Running the Publisher

Send test messages to the queue:

```bash
python asyncio_publisher.py
```

### Available Actions

The service handles the following message actions:

- `create_aspirant` - Create a new aspirant profile
- `update_user_messages` - Update user conversation history
- `check_jobmatch_cv_uploaded` - Check if CV is uploaded for a job match
- `get_job_description` - Retrieve job description for a match
- `get_featured_job_match_details` - Get featured job recommendations
- `get_cv_content` - Extract CV content for analysis
- `inform_cs_team` - Notify customer support team
- `update_user` - Update user profile information
- `update_document` - Update document data
- `get_featured_job` - Get personalized job recommendations
- `create_escalation_document` - Create support escalation

## Development

### Running Tests

```bash
python -m pytest tests/
```

### Code Style

This project follows PEP 8 style guidelines:

```bash
# Format code
black .

# Check style
flake8 .

# Type checking
mypy .
```

## Contributing

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/amazing-feature`
3. Commit your changes: `git commit -m 'Add amazing feature'`
4. Push to the branch: `git push origin feature/amazing-feature`
5. Open a Pull Request

## License

This project is part of the HiAzubi platform. See the main repository for license information.

## Support

For support and questions:
- Create an issue in this repository
- Contact the HiAzubi development team
- Check the main project documentation
