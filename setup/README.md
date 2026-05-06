# Bee-happy setup scripts

These scripts **verify Go 1.22+**, fetch **module dependencies** (`go mod download`), and **build** [`../server`](../server) (pure Go + `modernc.org/sqlite`, no separate C toolchain).

## Windows (PowerShell)

From the `bee-happy` directory:

```powershell
Set-ExecutionPolicy -Scope CurrentUser RemoteSigned -Force   # one-time if scripts are blocked
.\setup\setup.ps1
```

- If Go is missing, the script tries **`winget install GoLang.Go`** (needs winget).
- Use **`.\setup\setup.ps1 -SkipGoInstall`** to only check PATH and print install hints.

Then run the server:

```powershell
cd .\server
.\bee-delivery.exe
```

Optional env vars (see [`../server/README.md`](../server/README.md)): `BEE_ADDR`, `BEE_DATA_DIR`, `BEE_ADMIN_PIN`, `BEE_SESSION_SECRET`.

## macOS / Linux (bash)

```bash
chmod +x setup/setup.sh
./setup/setup.sh
```

Set `SKIP_INSTALL=1` to skip auto `brew` / `apt-get` attempts:

```bash
SKIP_INSTALL=1 ./setup/setup.sh
```

## HTML / htmx

Templates ship under `server/internal/web/templates/`
