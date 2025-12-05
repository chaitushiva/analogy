package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"log"
)

// Global variable to hold the final, enriched Ontology state
var OntologyData []UnifiedOrder

// --- 1. The Disconnected Data Sources ---
type FinanceRecord struct {
	OrderID string
	Revenue float64
	Status  string // e.g., "Paid", "Pending", "Expedited"
}
type LogisticsRecord struct {
	ShipmentID string
	OrderID    string
	DelayHours int
	Location   string
}

// --- 2. The Palantir Ontology Layer (The Digital Twin) ---
type UnifiedOrder struct {
	ID          string
	FinanceData FinanceRecord
	LogisticsData LogisticsRecord
	IsDelayedBySupplyChain bool
}

// --- 3. Data Ingestion & Unification (Palantir's Core Job) ---
func ConnectData(finances []FinanceRecord, logistics []LogisticsRecord) []UnifiedOrder {
	fmt.Println(">> PHASE 1: Data Ingestion & Unification (Palantir's Core Job) <<")
	orderMap := make(map[string]UnifiedOrder)
    
	for _, f := range finances {
		orderMap[f.OrderID] = UnifiedOrder{ID: f.OrderID, FinanceData: f}
	}
    for _, l := range logistics {
		if order, exists := orderMap[l.OrderID]; exists {
			order.LogisticsData = l
			orderMap[l.OrderID] = order
		}
	}
	unifiedOrders := make([]UnifiedOrder, 0, len(orderMap))
	for _, order := range orderMap {
		unifiedOrders = append(unifiedOrders, order)
	}
    fmt.Printf("   -> Created %d UnifiedOrder objects in the Ontology Layer.\n\n", len(unifiedOrders))
	return unifiedOrders
}

// --- 6. AIP Logic: The Action Layer (The Write-Back) ---
func AIPLogic(order UnifiedOrder) (string, UnifiedOrder) {
	if order.IsDelayedBySupplyChain {
		// THE ACTION: Change the Finance Status from "Pending" to "Expedited"
		order.FinanceData.Status = "Expedited"
		return fmt.Sprintf("Order %s: CRITICAL ACTION: AIP proposed **Expediting** and updated status.", order.ID), order
	}
	return fmt.Sprintf("Order %s: No critical action needed.", order.ID), order
}


// --- 4. The AIP Execution Engine (AI Analysis and Action Orchestration) ---
func AIPExecutionEngine(orders []UnifiedOrder) []UnifiedOrder {
	fmt.Println(">> PHASE 2: AIP EXECUTION ENGINE (AI Analysis and Action) <<")
    for i, order := range orders {
		// 1. AI Logic: Pattern Recognition
		isDelayed := order.LogisticsData.DelayHours > 24
		isPending := order.FinanceData.Status == "Pending"

		if isDelayed && isPending {
			order.IsDelayedBySupplyChain = true
            // 2. AIP Action Call: Execute the Logic
            actionMessage, updatedOrder := AIPLogic(order)
            orders[i] = updatedOrder // Write-back to the Ontology
            fmt.Printf("   -> %s\n", actionMessage)

		} else {
            order.IsDelayedBySupplyChain = false
			fmt.Printf("   -> Order %s: Status OK. No critical action needed.\n", order.ID)
		}
	}
    fmt.Println()
	return orders
}

// --- Web Server Handlers ---

// Handler to serve the UI (the simple HTML dashboard)
func uiHandler(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/html")
    fmt.Fprint(w, `
<!DOCTYPE html>
<html>
<head>
    <title>Palantir AIP Workflow Demo</title>
    <style>
        body { font-family: sans-serif; margin: 40px; }
        .data-source { border: 1px solid #ccc; padding: 15px; margin-bottom: 20px; }
        .critical { color: white; background-color: #d9534f; padding: 5px; border-radius: 5px; }
        .ok { color: white; background-color: #5cb85c; padding: 5px; border-radius: 5px; }
        h2 { border-bottom: 2px solid #000; padding-bottom: 10px; }
    </style>
</head>
<body>
    <h1>🚀 Palantir AIP Workflow Demo (Dockerized Go)</h1>
    <h2>Final Operational State</h2>
    <p>This dashboard queries the containerized AIP service to see the final, acted-upon state of the Ontology.</p>
    
    <div id="results">Loading...</div>

    <script>
        fetch('/api/status')
            .then(response => response.json())
            .then(data => {
                let html = '<h3>Dashboard Summary: Critical Orders: ' + data.delayedCount + '</h3>';
                data.orders.forEach(order => {
                    const statusClass = order.IsDelayedBySupplyChain ? 'critical' : 'ok';
                    const statusText = order.IsDelayedBySupplyChain ? 'CRITICAL - AIP ACTED' : 'OK';

                    html += '<div class="data-source">';
                    html += '<strong>Order ID:</strong> ' + order.ID + ' | ';
                    html += '<strong>Final Finance Status:</strong> ' + order.FinanceData.Status + ' | ';
                    html += '<strong>Logistics Delay:</strong> ' + order.LogisticsData.DelayHours + 'h | ';
                    html += '<span class="' + statusClass + '">' + statusText + '</span>';
                    html += '</div>';
                });
                document.getElementById('results').innerHTML = html;
            });
    </script>
</body>
</html>
    `)
}

// Handler to return the Ontology data as JSON (the AIP Service API endpoint)
func statusHandler(w http.ResponseWriter, r *http.Request) {
    delayedCount := 0
    for _, order := range OntologyData {
        if order.IsDelayedBySupplyChain {
            delayedCount++
        }
    }
    
    response := struct {
        Orders       []UnifiedOrder `json:"orders"`
        DelayedCount int            `json:"delayedCount"`
    }{
        Orders: OntologyData,
        DelayedCount: delayedCount,
    }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
    // --- 1. INITIALIZATION: Run the entire Palantir Workflow once at startup ---
	financeData := []FinanceRecord{
		{"ORD-1001", 1500.00, "Paid"},
		{"ORD-1002", 2300.50, "Pending"}, 
		{"ORD-1003", 450.00, "Paid"},
	}

	logisticsData := []LogisticsRecord{
		{"SHIP-A", "ORD-1001", 30, "Warehouse A"},
		{"SHIP-B", "ORD-1002", 72, "Port B"},
		{"SHIP-C", "ORD-1003", 5, "Customer C"},
	}

    // Run Phases 1 & 2 to generate the final, acted-upon Ontology
    unifiedOrders := ConnectData(financeData, logisticsData)
    OntologyData = AIPExecutionEngine(unifiedOrders)
    
    // --- 2. START THE DOCKERIZED WEB SERVER ---
	http.HandleFunc("/", uiHandler) 
	http.HandleFunc("/api/status", statusHandler) 

	port := ":8080"
    log.Printf("AIP Docker Service running on http://localhost%s", port)
	log.Fatal(http.ListenAndServe(port, nil))
}