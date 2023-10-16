# permissions-api helm chart
Permissions Manager API helm chart to deploy it in k8s.

## To consider
This is a simple helm chart for a simple application. The only thing to consider on it is the env values and the secrets.

`envValues` section expect some parameters, plain text as are not considered secrets.
`secrets` section expect the name of existing secrets in the cluster. The secrets needs to have the value in an specific field:

```
- name: SLACK_BOT_TOKEN:
    valueFrom:
    secretKeyRef:
        name: {{ .Values.envValues.slackBotToken }}
        key: token
- name: DB_PASSWORD:
    valueFrom:
    secretKeyRef:
        name: {{ .Values.envValues.dbPassword }}
        key: password
- name: ENC_KEY:
    valueFrom:
    secretKeyRef:
        name: {{ .Values.envValues.encKey }}
        key: key
- name: TELEPORT_PASSWORD:
    valueFrom:
    secretKeyRef:
        name: {{ .Values.envValues.teleportPassword }}
        key: password
- name: TELEPORT_TOTP:
    valueFrom:
    secretKeyRef:
        name: {{ .Values.envValues.teleportTotp }}
        key: secret
```

As you can see, you define the secret name in the value field for each key (in the values.yaml) and the secret value should come in the indicated keys of each secret (token, password, key, password and secret, depending on the secret.) 