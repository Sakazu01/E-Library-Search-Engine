SRC_DIR     := src
MAIN        := ./$(SRC_DIR)/backend/app

# Define phony targets
.PHONY: run

# Run the program
run: 
	go run $(MAIN)