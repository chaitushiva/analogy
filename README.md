# analogy# 🚀 Palantir AIP Workflow Analogy (Dockerized Go)

This project provides a simple, runnable analogy of Palantir's architecture, specifically demonstrating the workflow of **Data Ingestion**, the **Unified Ontology**, the **AIP (AI Platform) Execution Engine**, and the final **Operational Action** (Write-back).

The Go application simulates a containerized AIP service that:
1.  **Connects Disconnected Data** (Finance & Logistics).
2.  **Creates a Unified Ontology** (the `UnifiedOrder` object).
3.  **Runs AI Logic** (identifying critical, delayed, and unpaid orders).
4.  **Executes an Action** (changing the critical order's status from "Pending" to "**Expedited**").
5.  **Exposes a Dashboard** that reads the final, acted-upon state.

## 🛠️ How to Run the Demo

### Prerequisites
* [Go](https://golang.org/dl/) (to inspect the code)
* [Docker](https://www.docker.com/products/docker-desktop) (to build and run the container)

### Steps

1.  **Clone the Repository**
    ```bash
    git clone <your-repo-link>
    cd analogy
    ```

2.  **Build the Docker Image**
    This command compiles the Go application and packages it into a small, runnable container image.
    ```bash
    docker build -t analogy .
    ```

3.  **Run the Container**
    This command starts the container, running the Go web server and mapping the internal port 8080 to your local machine's port 8080.
    ```bash
    docker run -p 8080:8080 analogy
    ```
    *(You will see the Go application log its startup phases and the action it takes on `ORD-1002`.)*

4.  **View the Dashboard**
    Open your web browser and navigate to:
    ```
    http://localhost:8080
    ```
    The dashboard will show the final state of the Ontology, confirming that Order **ORD-1002** was flagged as critical, and its final status was successfully updated to **Expedited** by the AIP action.

---

## 📂 Project Files

| File | Role |
| :--- | :--- |
| `main.go` | The complete containerized AIP Execution Engine logic (Go web server). |
| `Dockerfile` | Multi-stage build instructions for the container image. |
| `README.md` | This instructional guide. |
| `.gitignore` | Standard file to ignore Go build artifacts. |