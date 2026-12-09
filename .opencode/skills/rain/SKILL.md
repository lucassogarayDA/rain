---
name: rain
description: Usa esta skill cuando necesites compilar, verificar, empaquetar o diagnosticar proyectos Android con el binario rain de este repositorio, o cuando debas leer o escribir rain.toml.
---

# Rain

Rain compila y firma APKs Android sin Gradle ni Android Studio. Es un binario Go que orquesta `aapt2`, `javac`, `kotlinc`, `d8`/R8, `zipalign` y `apksigner`.

## Mapa rápido

- Código del CLI: `main.go` → `internal/cli` (Cobra).
- Pipeline real: `internal/build/pipeline.go`.
- Esquema de `rain.toml`: `internal/config/config.go`.
- Toolchain gestionado: `~/.rain` (`bin/`, `toolchain/`, `store/v1/`).
- Binario local: `./rain` (ignorado por git). Se regenera con `make build`.

## Flujo recomendado

1. Compila el binario:

```sh
make build
```

2. Prepara el toolchain. El perfil `simple` no instala Kotlin; para Kotlin/Compose usa `complex`:

```sh
./rain doctor --fix --profile complex
```

3. Compila un ejemplo. No ejecutes `rain build` en la raíz del repo: su `rain.toml` apunta a `app/`, que no existe.

```sh
./rain --devlog build examples/compose
```

4. Verifica la firma:

```sh
java -jar ~/.rain/toolchain/apksigner.jar verify --verbose \
  examples/compose/app/build/app-debug.apk
```

## Comandos más usados

```sh
./rain init --template completo MiApp
cd MiApp && ../rain build
../rain check --fast
../rain build --release --allow-debug-signing
../rain doctor --profile complex --json
../rain lint --install
../rain fmt --check
../rain gradle ../proyecto-gradle
../rain deps tree
../rain clean
```

## Reglas críticas

- `rain build` lee `rain.toml` del directorio actual. Con `[dir]`, entra en ese directorio si contiene `rain.toml`; si no, intenta layout plano con `AndroidManifest.xml` en la raíz o en `src/main/`.
- Sin `rain.toml`, el layout plano usa `app.properties` y el `package` del manifest. `rain.toml` siempre tiene prioridad.
- `rain check` solo compila tipos: no genera DEX, no empaqueta y no firma. `--fast` es incremental y menos exhaustivo.
- `rain.toml` es estricto: una clave desconocida falla. Las claves raíz `mode`, `dependencies` y `modules` deben ir antes de cualquier `[tabla]`.
- En `mode = "simple"` las dependencias se usan tal cual. En `mode = "completo"` se resuelve el cierre transitivo de los POMs.
- Un release sin `[signing]` se firma con la keystore de debug y avisa; `--allow-debug-signing` solo cambia el aviso. Para firma propia configura `[signing]`.
- `rain doctor` sale con código 3 si faltan dependencias. `rain build`/`check` salen con 2 si falta `android.jar` o hay un flag inválido.
- No edites a mano `build/`, `cache/` ni `.rain-deps/`. Regenera con Rain.
- Para builds de APK en este repo usa siempre `./rain --devlog build`.

## Referencias

- [Comandos y flags](references/comandos.md)
- [rain.toml](references/rain-toml.md)
- [Flujo de build](references/flujo-build.md)
