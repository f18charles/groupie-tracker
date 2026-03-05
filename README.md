# 🎸 Groupie Tracker

[![Go Version](https://img.shields.io/badge/Go-1.16+-00ADD8?style=for-the-badge&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-blue?style=for-the-badge)](LICENSE)
[![Testing](https://img.shields.io/badge/Test-Driven_Development-green?style=for-the-badge)](#-test-driven-development)

A full-stack web application built with Go that visualizes artist data from a RESTful API. This project was developed using **Test-Driven Development (TDD)** methodology by a team of three developers.

![Groupie Tracker Demo](https://via.placeholder.com/800x400?text=Groupie+Tracker+Screenshot)

## 📋 Table of Contents
- [Overview](#-overview)
- [Features](#-features)
- [Tech Stack](#-tech-stack)
- [Project Structure](#-project-structure)
- [Test-Driven Development](#-test-driven-development)
- [Team Roles](#-team-roles)
- [Installation](#-installation)
- [Usage](#-usage)
- [Testing](#-testing)
- [API Reference](#-api-reference)
- [Contributing](#-contributing)
- [Team](#-team)
- [License](#-license)

## 🌟 Overview

Groupie Tracker consumes an API containing information about various bands and artists, processing and displaying the data through multiple visualizations. Users can explore:

- **Artist profiles** with images and biographies
- **Band members** and formation details
- **Upcoming and past concert locations**
- **Tour dates** and schedules
- **Relationships** between artists, locations, and dates

Built with clean architecture and 100% Test-Driven Development, this project demonstrates robust software engineering practices.

## ✨ Features

### Core Features
- **Artist Gallery** - Browse all artists in a responsive card grid layout
- **Artist Details** - View comprehensive information about each artist:
  - Artist image and name
  - Creation year and first album date
  - Band members list
  - Past and upcoming concert locations
  - Concert dates
  - Tour schedule (dates mapped to locations)

### Technical Features
- **Test-Driven Development** - 100% test coverage approach
- **Concurrent API Calls** - Goroutines for parallel data fetching
- **Responsive Design** - Mobile-first CSS with Flexbox/Grid
- **Graceful Error Handling** - Custom error pages and fallbacks
- **Template Caching** - Optimized template rendering
- **RESTful API Integration** - Consumes multiple API endpoints

## 🛠️ Tech Stack

### Backend
- **Language:** Go (Golang)
- **Testing:** Go's built-in `testing` package
- **HTTP:** Standard `net/http` package
- **Templates:** `html/template` with custom functions
- **Concurrency:** Goroutines and channels

### Frontend
- **HTML5** - Semantic structure
- **CSS3** - Styling with Flexbox/Grid
- **Vanilla JavaScript** - DOM manipulation (minimal)

## 📁 Project Structure

```
groupie-tracker/
│
├── main.go                    # Entry point - server initialization
├── main_test.go               # Integration tests
│
├── handlers/
│   ├── handlers.go            # HTTP route handlers
│   ├── handlers_test.go       # Handler tests (TDD)
│   ├── api.go                  # API client functions
│   └── api_test.go             # API client tests (TDD)
│
├── models/
│   ├── models.go               # Data structures
│   └── models_test.go          # Model tests (TDD)
│
├── templates/
│   ├── index.html              # Homepage with artist grid
│   ├── artist.html             # Individual artist details
│   ├── error.html              # Error page template
│   └── template_test.go        # Template function tests (TDD)
│
├── static/
│   ├── css/
│   │   └── style.css           # Main stylesheet
│   └── js/
│       └── main.js              # Frontend interactions
│
├── testutils/
│   └── testutils.go            # Shared test helpers
│
├── go.mod                       # Go module file
├── go.sum                       # Go module checksums
└── README.md                    # Project documentation
```

## 🧪 Test-Driven Development

This project was built using **Test-Driven Development (TDD)** methodology:

### TDD Workflow
1. **🔴 RED** - Write a failing test
2. **✅ GREEN** - Write minimal code to pass the test
3. **🔄 REFACTOR** - Clean up code while keeping tests green

### Test Coverage
- **Unit Tests** - Individual components (models, handlers, API client)
- **Integration Tests** - End-to-end functionality
- **Template Tests** - HTML rendering and formatting functions
- **Edge Cases** - Error handling, invalid inputs, empty responses

### Running Tests
```bash
# Run all tests
go test -v ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test -v ./handlers
go test -v ./models
go test -v ./templates
```

## 👥 Team Roles

### Team Member 1(Iimoh): Backend (API & Data)
- **Focus:** Data fetching, models, API integration
- **Tests:** API client tests, model validation
- **Responsibilities:**
  - Implement data models and validation
  - Create mock API servers for testing
  - Write tests for API error cases
  - Ensure data integrity

### Team Member 2(Fcharles): Backend (Handlers & Server)
- **Focus:** HTTP handlers, routing, server logic
- **Tests:** Handler tests, error handling
- **Responsibilities:**
  - Write tests for HTTP handlers
  - Implement server routes
  - Test error handling scenarios
  - Create test helpers

### Team Member 3(Bkoimett): Frontend (Templates & UI)
- **Focus:** HTML templates, CSS, template functions
- **Tests:** Template rendering, CSS responsiveness
- **Responsibilities:**
  - Write tests for template functions
  - Implement UI components
  - Test responsive design
  - Ensure cross-browser compatibility

## 🚀 Installation

### Prerequisites
- Go 1.16 or higher
- Git

### Steps

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/groupie-tracker.git
cd groupie-tracker
```

2. **Install dependencies**
```bash
go mod download
```

3. **Run the application**
```bash
go run main.go
```

4. **Open your browser**
```
http://localhost:8080
```

## 📖 Usage

### Starting the Server
```bash
# Default port 8080
go run main.go

# Or specify a custom port
PORT=3000 go run main.go
```

### Accessing the Application
1. Open your web browser to `http://localhost:8080`
2. Browse the artist gallery
3. Click on any artist card to view details
4. Explore concert locations, dates, and tour schedules

### Example Routes
| Route | Description |
|-------|-------------|
| `/` | Homepage - Artist gallery |
| `/artist?id=1` | Details for artist with ID 1 |
| Any invalid route | Custom 404 error page |

## 🔌 API Reference

The application consumes the Groupie Trackers API:

**Base URL:** `https://groupietrackers.herokuapp.com/api`

| Endpoint | Description | Data Includes |
|----------|-------------|---------------|
| `/artists` | Artist information | Name, image, members, creation date, first album |
| `/locations/{id}` | Concert locations | Past and upcoming venues |
| `/dates/{id}` | Concert dates | Past and upcoming tour dates |
| `/relation/{id}` | Relationship data | Dates mapped to locations |

### Data Structure Example
```json
{
  "id": 1,
  "name": "Queen",
  "image": "https://example.com/queen.jpg",
  "members": ["Freddie Mercury", "Brian May"],
  "creationDate": 1970,
  "firstAlbum": "1973-07-13"
}
```

## 🧪 Testing

### Run All Tests
```bash
go test -v ./...
```

### Run Tests with Coverage Report
```bash
go test -cover -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Test Specific Package
```bash
# Test handlers package
go test -v ./handlers

# Test models package
go test -v ./models

# Test templates package
go test -v ./templates
```

### Integration Tests
```bash
go test -v -run Integration
```

## 🤝 Contributing

This project was developed for educational purposes. If you'd like to contribute:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Write tests first (TDD approach)
4. Implement your changes
5. Commit your changes (`git commit -m 'Add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

## 👨‍💻 Team

### Development Team

| Name | Role | Responsibilities |
|------|------|------------------|
| [Ivy Imoh] | Backend API Developer | Data models, API integration, tests |
| [Favour Charles] | Backend Server Developer | HTTP handlers, routing, server logic |
| [Benjamin Koimett (lead)] | Frontend Developer | HTML templates, CSS, UI tests |

### Mentors
- Zone01 Kisumu Staff

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- **Zone01 Kisumu** - For the project curriculum and guidance
- **The Go Community** - For excellent documentation and best practices
- **Groupie Trackers API** - For providing the data

## 🎯 Learning Outcomes

Through this project, we learned:

- **Test-Driven Development** methodology in practice
- **Go concurrency** with goroutines and channels
- **HTTP server** implementation in Go
- **API integration** and JSON parsing
- **HTML templating** with custom functions
- **Responsive CSS** design principles
- **Team collaboration** with Git
- **Error handling** and graceful degradation

---

**Made with ❤️ by the Groupie Tracker Team**  
*Zone01 Kisumu - Module 1 Project*