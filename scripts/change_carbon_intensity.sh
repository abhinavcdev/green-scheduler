#!/bin/bash

# This script changes the carbon intensity value in the Green Scheduler's mock provider
# Usage: ./change_carbon_intensity.sh <value>

if [ $# -ne 1 ]; then
  echo "Usage: $0 <carbon_intensity_value>"
  exit 1
fi

CARBON_INTENSITY=$1
POD_NAME=$(kubectl get pods -n green-scheduler -o jsonpath='{.items[0].metadata.name}')

echo "Changing carbon intensity to $CARBON_INTENSITY in pod $POD_NAME"

# Create a temporary script to change the carbon intensity
cat > /tmp/change_intensity.go <<EOF
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/abhinavcdev/green-scheduler/pkg/energy"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Usage: go run change_intensity.go <value>")
		os.Exit(1)
	}

	value, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil {
		fmt.Printf("Error parsing value: %v\n", err)
		os.Exit(1)
	}

	// Create a mock provider and set the carbon intensity
	provider := energy.NewMockProvider()
	provider.SetCarbonIntensity(value)
	fmt.Printf("Carbon intensity set to %f\n", value)
}
EOF

# Copy the script to the pod
kubectl cp /tmp/change_intensity.go green-scheduler/$POD_NAME:/tmp/change_intensity.go -n green-scheduler

# Execute the script in the pod
kubectl exec -it $POD_NAME -n green-scheduler -- sh -c "cd /tmp && go run change_intensity.go $CARBON_INTENSITY"

# Clean up
rm /tmp/change_intensity.go

echo "Carbon intensity change request sent"
