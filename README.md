# permissions-api 
Permissions Manager API to integrate Slack with **Self Hosted Teleport**, allowing users to request permissions on a private channel by commands. Intended to provide a close effect to the Enterprise escalation feature offered by Teleport, but by other path (and less powerful)

**NOTE:** This project is not under active maintenance, but could inspire the community.

## Available Commands
The commands should be created in the [Slack Api app](https://api.slack.com/).

This bot is inteded to have:
```
/init -> Intended to create a MFA configuration
/check <mfa-code> -> Intended to check that your MFA codes are correctly generated
/promote <mfa-code> <optional-promotion-level> -> Intended to request the permissions promotion. Optionally you can request which level of permissions are you requesting. By default it is the lower (first indicated) permissions level that can be scalated
/demote -> To reduce your permissions to the base level
```

## Configuration
This application requires some parameters to work, most of them mandatory, passed as Env vars:

```
SLACK_BOT_TOKEN="XXXXXXX" -> Slack App provided token for your workspace 
SLACK_CHANNEL_ID="XXXXX" -> Slack private channel id where the users will post the commands to request permissions
SLACK_APP_NAME="XXXX" -> Used to generate custom TOTP URI, not mandatory
DB_HOST="127.0.0.1" -> MongoDB host
DB_PORT="27017" -> MongoDB Port
DB_USER="" -> MongoDB Username
DB_PASSWORD="" -> MongoDB Password
DB_NAME="permissions_manager" -> MongoDB Database name
ENC_KEY="<32 bytes string>" -> Key to encrypt the MFA secrets in your DB
TELEPORT_ENDPOINTS="XXXX:YYY" -> Teleport endpoint, format as IP:PORT
GROUPS="group1,group2" -> Groups to scale separated by comma. From lower permissions to higher
TELEPORT_USER="" Teleport Username to reach the api. If this is not defined, the app will consider your current default profile as credentials
TELEPORT_PASSWORD="" Teleport User password to reach the API
TELEPORT_TOTP="" -> TOTP Secret for the Teleport user used to connect to the API

```


## App manifest
Here you can find an app manifest that defines permissions and commands required by the bot:

```
{
    "display_information": {
        "name": "PermissionsManager"
    },
    "features": {
        "bot_user": {
            "display_name": "PermissionsManager",
            "always_online": true
        },
        "slash_commands": [
            {
                "command": "/init",
                "url": "https://<your-hostname>/slack/init",
                "description": "Init the 2FA process",
                "should_escape": false
            },
            {
                "command": "/check",
                "url": "https://<your-hostname>/slack/check",
                "description": "Check if your TOTP generation works correctly",
                "usage_hint": "<topt-code>",
                "should_escape": false
            },
            {
                "command": "/promote",
                "url": "https://<your-hostname>/slack/promote",
                "description": "Promote your user with higher permissions",
                "usage_hint": "<totp-code> <access-level (optional)>",
                "should_escape": false
            },
            {
                "command": "/demote",
                "url": "https://<your-hostname>/slack/demote",
                "description": "Demote the permissions for the requester user",
                "should_escape": false
            }
        ]
    },
    "oauth_config": {
        "scopes": {
            "bot": [
                "chat:write",
                "chat:write.customize",
                "files:write",
                "commands"
            ]
        }
    },
    "settings": {
        "org_deploy_enabled": false,
        "socket_mode_enabled": false,
        "token_rotation_enabled": false
    }
}
```

## Considerations
Consider to have the endpoint `/totp/qr/` not public or even not exposed, is not easy but can leak private information.

## License
This project is licensed under the MIT License - see below for details.

```
MIT License

Copyright (c) 2026 Clovr Labs

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```