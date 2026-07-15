@_default:
    just --list

dev:
    templ generate -watch \
        -watch-pattern '(.+\.go$)|(.+\.templ$)|(.+\.css$)|(.+\.js$)' \
        -cmd "go run ./cmd/server" \
        -proxy "http://localhost:8080"

deploy:
    ./scripts/deploy.sh

pull-data:
    ./scripts/pull-data.sh
