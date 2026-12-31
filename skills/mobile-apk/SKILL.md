---
name: mobile-apk
description: 'Invoke for authorized Android APK static/dynamic analysis: manifest, components, secrets, pinning, storage, backend APIs.'
---

# Android APK

## Fluxo
1. `aapt2 dump badging app.apk`; `apktool d app.apk -o out`; `jadx -d src app.apk`.
2. Manifest: components exportados, deep links, networkSecurityConfig, WebView, permissions.
3. Segredos: `strings`, grep (api_key, secret, token, firebase, bearer, aws, jwt); assets/resources; libs .so.
4. Estático: MobSF; REA/Ghidra para nativo.
5. Dinâmico (emulador): Frida/objection (`android sslpinning disable`), root detection, storage (SharedPreferences/SQLite), drozer/adb para components.
6. Backend: extrair hosts/tokens → `api_contract`/`idor_bola`/`jwt_attack`.
## Evidência
Arquivo:linha do segredo + hash; PoC/observação; nunca distribuir binário.
