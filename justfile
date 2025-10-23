set dotenv-load

out := "internal/server/public/colors.css"

colors:
    whiskers flavor.tera --flavor latte > {{out}}
    echo "" >> {{out}}
    echo "@media (prefers-color-scheme: dark) {" >> {{out}}
    whiskers flavor.tera --flavor mocha >> {{out}}
    echo "}" >> {{out}}
    bunx prettier --write {{out}}

dev:
    go tool goreman -b 9000 start
