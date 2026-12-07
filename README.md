# ProxyAuth

Details later.

## Configuration
```ini
# Basic settings
PORT=8080
# SQLite database path (optional)
DB_PATH="data/tokens.db"
# Admin key (change before deployment)
ADMIN_KEY="admin123"
```

The server exits if the database cannot be initialized. The example admin key must be changed before deployment.

## Routes

- auth
  - auth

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