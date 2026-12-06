# ProxyAuth

Details later.

## Configuration
```ini
# Basic settings
PORT=8080
# Admin key
ADMIN_KEY="admin123"
# Server version
SERVER_VERSION=1.0.0
```

## Routes

- auth
  - auth

    Auth by token

    HEADERS:
    ```json
    {
        "Authorization": "yourtoken"
    }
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