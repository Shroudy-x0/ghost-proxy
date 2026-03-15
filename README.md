# 👻 Ghost-Proxy: HTTP Traffic Inspector

Ghost-Proxy is a lightweight, custom HTTP proxy and traffic inspector written in Go. It is designed for security research, allowing users to intercept, analyze, and log web traffic in real-time. 

While standard proxies can be bloated, this tool focuses on visibility. It explicitly captures and exposes hidden HTTP headers and intercepts `POST` request bodies, making it useful for analyzing authentication flows, debugging web applications, or inspecting malicious payloads (such as SQL injection attempts) during security assessments.

## ⚙️ Core Features
* **Real-Time Traffic Logging:** Captures and displays incoming connections, HTTP methods, and target URLs.
* **Deep Header Inspection:** Extracts and logs all HTTP headers (User-Agents, session tokens, etc.) sent by the client.
* **POST Payload Interception:** Automatically detects `POST` requests and reads the hidden body payloads (e.g., form submissions, JSON data, or injection strings).
* **Lightweight & Fast:** Built entirely with Go's standard `net/http` library.

## 🚀 How to Run
Ensure you have Go installed, then run the following from your terminal:

```bash
go run main.go
