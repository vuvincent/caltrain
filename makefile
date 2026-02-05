.PHONY: all cli backend raycast-dev raycast-build install-all

all: cli
	@echo "✅ CLI built successfully"

cli:
	@go build -o ~/.local/bin/train .
	@echo "🚅 CLI compiled. Run with 'train'"

backend:
	@echo "🔨 Building backend binary..."
	@cd backend && go build -o caltrain-backend .
	@mkdir -p raycast-extension/assets
	@cp backend/caltrain-backend raycast-extension/assets/
	@echo "✅ Backend binary built and copied to raycast-extension/assets/"

raycast-dev: backend
	@echo "📦 Installing Raycast extension dependencies..."
	@cd raycast-extension && npm install
	@echo "✅ Ready for development"
	@echo ""
	@echo "To start development:"
	@echo "  cd raycast-extension && npm run dev"

raycast-build: backend
	@echo "📦 Installing dependencies and building Raycast extension..."
	@cd raycast-extension && npm install && npm run build
	@echo "✅ Raycast extension built successfully"
	@echo ""
	@echo "To install the extension:"
	@echo "1. Open Raycast Settings"
	@echo "2. Go to Extensions tab"
	@echo "3. Click '+' → 'Import Extension'"
	@echo "4. Select: $(PWD)/raycast-extension"

install-all: cli raycast-build
	@echo ""
	@echo "✅ All components installed!"
	@echo ""
	@echo "CLI: Available as 'train' command"
	@echo "Raycast Extension: Ready to import"
	@echo ""
	@echo "Next steps:"
	@echo "1. Import the Raycast extension (see instructions above)"
	@echo "2. Run 'train' or use Raycast to configure your station"
