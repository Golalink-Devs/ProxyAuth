# ProxyAuth

[![ci](https://github.com/Golalink-Devs/ProxyAuth/actions/workflows/ci.yml/badge.svg)](https://github.com/Golalink-Devs/ProxyAuth/actions/workflows/ci.yml)
[![go](https://img.shields.io/github/go-mod/go-version/Golalink-Devs/ProxyAuth)](go.mod)

A lightweight auth server for [LavaProxy](https://github.com/Golalink-Devs/LavaProxy) or you can even use it as other verify system!

## Configuration
```ini
# Basic settings
PORT=8081
HOST="127.0.0.1"
# SQLite database path (optional)
DB_PATH="data/tokens.db"
# Admin key (change before deployment)
ADMIN_KEY="admin123"
```

The server exits if the database cannot be initialized. The example admin key must be changed before deployment.

## Routes

- auth
  - verify

    Auth by token

    HEADERS:
    ```json
    {
        "X-Admin-Key": "youradminkey"
    }
    ```

    JSON:
    ```json
    {"token": "yourtoken"}
    ```

- admin
  - create

    Create token

    HEADERS:
    ```json
    {
        "X-Admin-Key": "youradminkey"
    }
    ```

    JSON:
    ```json
    {
        "token": "yourtoken"
    }
    ```
  - delete

    Delete token

    HEADERS:
    ```json
    {
        "X-Admin-Key": "youradminkey"
    }
    ```

    JSON:
    ```json
    {
        "token": "yourtoken"
    }
    ```

## License

This project is licensed under [GPL-3.0 License](/LICENSE). See LICENSE for details.