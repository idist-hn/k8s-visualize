.PHONY: backend frontend dev install

# Install dependencies
install:
	cd backend && go mod tidy
	cd frontend && npm install

# Run backend
backend:
	cd backend && go run main.go -kubeconfig=../kubeconfig.conf

# Run frontend
frontend:
	cd frontend && npm run dev

# Build backend
build-backend:
	cd backend && go build -o k8s-visualize .

# Build frontend
build-frontend:
	cd frontend && npm run build

# Run both (requires tmux or run in separate terminals)
dev:
	@echo "Run 'make backend' in one terminal"
	@echo "Run 'make frontend' in another terminal"

