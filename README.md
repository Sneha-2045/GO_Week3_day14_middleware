# Day 4 – Middleware Patterns and Logging in Go

## Overview

This project demonstrates how to implement custom middleware in Go using the standard `net/http` package. The middleware logs details of every incoming HTTP request, including the request method, URL path, client IP address, and request processing time.

The project also includes multiple API endpoints that return JSON responses, making it a simple example of middleware integration in a RESTful API.

---

## Objectives

- Understand middleware patterns in Go
- Implement custom logging middleware
- Log HTTP request information
- Measure request execution time
- Build multiple API endpoints
- Return JSON responses

---

## Project Structure

```
day4-middleware-logging/
│── go.mod
│── main.go
│── middleware.go
│── handler.go
│── README.md
```

---

## Technologies Used

- Go 1.22+
- net/http
- encoding/json
- log
- time

No third-party packages are required.

---

## Features

- Custom Logging Middleware
- Logs HTTP Method
- Logs Request URL
- Logs Client IP Address
- Measures Request Duration
- Multiple API Endpoints
- JSON Responses
- Uses Go Standard Library

---

## API Endpoints

### Home Endpoint

**URL**

```
GET /
```

**Response**

```json
{
    "message": "Welcome to Go Middleware Example",
    "status": "success"
}
```

---

### About Endpoint

**URL**

```
GET /about
```

**Response**

```json
{
    "message": "This is the About API",
    "status": "success"
}
```

---

## Middleware Functionality

The logging middleware records the following information for every request:

- HTTP Method
- Request Path
- Client IP Address
- Total Request Processing Time

Example terminal output:

```
------------------------------------
Method : GET
Path   : /
Remote : 127.0.0.1:52748
Completed in 183.421µs
------------------------------------
```

---

## Running the Project

### Create the Project

```bash
mkdir day4-middleware-logging
cd day4-middleware-logging
```

Initialize Go module:

```bash
go mod init day4-middleware-logging
```

Run the application:

```bash
go run .
```

Server Output:

```
Server started on :8080
```

---

## Testing the API

### Home Endpoint

```bash
curl http://localhost:8080/
```

Expected Response

```json
{
    "message":"Welcome to Go Middleware Example",
    "status":"success"
}
```

---

### About Endpoint

```bash
curl http://localhost:8080/about
```

Expected Response

```json
{
    "message":"This is the About API",
    "status":"success"
}
```

---

## How Middleware Works

1. Client sends an HTTP request.
2. The request first passes through the Logging Middleware.
3. Middleware logs request details.
4. Middleware forwards the request to the appropriate handler.
5. Handler processes the request and sends a response.
6. Middleware records the execution time before completing the request.

Flow Diagram:

```
Client Request
      │
      ▼
Logging Middleware
      │
      ▼
HTTP Handler
      │
      ▼
JSON Response
```

---

## Concepts Learned

- Middleware in Go
- HTTP Handlers
- http.Handler Interface
- http.HandlerFunc
- ServeMux Routing
- Logging Requests
- Measuring Execution Time
- JSON Encoding
- REST API Basics
- Error Handling

---

## Packages Used

| Package | Purpose |
|----------|---------|
| net/http | HTTP server and routing |
| encoding/json | JSON encoding |
| log | Logging request details |
| time | Measuring request duration |

---

## Future Improvements

- Add Authentication Middleware
- Add CORS Middleware
- Implement Request ID Middleware
- Add Panic Recovery Middleware
- Log Requests to a File
- Add Structured JSON Logging
- Add Unit Tests
- Support HTTP POST, PUT, and DELETE Methods

---

## Learning Outcome

By completing this project, you will learn how middleware fits into the request lifecycle of a Go web server. You will gain hands-on experience in creating reusable middleware components, logging HTTP requests, measuring request performance, and building maintainable REST APIs using Go's standard library.
