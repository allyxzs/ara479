.PHONY: demo serve grafico teste vet assets

demo:
	./ara479 demo

serve:
	./ara479 serve

grafico:
	./ara479 grafico

teste:
	go test ./...

vet:
	go vet ./...

assets:
	python3 tools/gerar_assets.py
