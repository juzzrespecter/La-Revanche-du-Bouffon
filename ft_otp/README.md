# OTP Generator
Reimplementación de algoritmo HMAC para generar códigos TOTP.

### Usage

Para desplegar aplicación en un entorno aislado:
```bash
make deploy
```
Uso:
```bash
./ft_otp [-g NEW_KEY] [-k KEY_FILE] 
```

### Utils
Generar caca:
```bash
openssl rand -hex 64 | xclip -sel clip
```

### Docs interesantes

Vulnerabilidad de reuso de nonces usando AES-GCM en go:
- https://dev.to/js402/go-aes-gcm-a-security-deep-dive-3ec8