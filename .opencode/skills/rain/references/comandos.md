# Comandos y flags de rain

Todo lo de este documento sale de `internal/cli/*.go`. Rain usa Cobra y traduce su ayuda al español.

## Convenciones

- Uso general: `rain [comando] [flags]`.
- Flags globales, válidos en cualquier subcomando:
  - `-v, --verbose` (bool, `false`): muestra detalles de ejecución.
  - `-q, --quiet` (bool, `false`): solo muestra errores.
  - `--no-color` (bool, `false`): desactiva colores ANSI. `NO_COLOR` no vacío hace lo mismo.
  - `--devlog` (bool, `false`): muestra logs de desarrollo de las funciones del CLI.
  - `-h, --help` y `--version` los añade Cobra. `--version` imprime `rain <versión>`.
- La forma antigua de un guion sigue aceptada para esta lista: `-release`, `-android-jar`, `-mode`, `-name`, `-package`, `-profile`, `-json`, `-fix`, `-install`, `-yes`, `-module`, `-dry-run`, `-offline`, `-Xbackend-threads`, etc. Se normaliza a `--`. Prefiere siempre `--`.
- Comandos generados por Cobra: `rain completion [bash|zsh|fish|powershell]` y `rain help [comando]`. No hay comandos ocultos propios.
- Códigos de salida:
  - `0`: éxito.
  - `1`: error general, hallazgos de lint o `fmt --check` con ficheros pendientes.
  - `2`: error de uso (`usageErr`): falta `android.jar`, valor inválido de `--Xbackend-threads`, directorio inválido sin `rain.toml` ni manifest, perfil desconocido, plantilla desconocida, package inválido.
  - `3`: `rain doctor` terminó con dependencias obligatorias ausentes.

## init

Crea un proyecto Android listo para compilar.

```sh
rain init [dir]
rain init --template completo MiApp
```

- Args: máximo 1 directorio. `--dir` tiene prioridad sobre el argumento posicional.
- Escribe `rain.toml`, `app/AndroidManifest.xml`, `app/res/values/strings.xml`, `app/res/values/themes.xml` y `app/java/<package>/MainActivity.java` (simple) o `.kt` (completo).

| Flag | Tipo | Defecto | Descripción |
|---|---|---|---|
| `--template` | string | `""` | Plantilla: `simple` o `completo`. |
| `--mode` | string | `""` | Alias de `--template`. Solo se usa si `--template` está vacío. |
| `--name` | string | `""` → `MiApp` | Nombre de la app. |
| `--package` | string | `""` → `com.rain.<slug>` | Package id. Debe ser un identificador Java válido por componentes. |
| `--version` | string | `""` → `1.0` | Versión inicial. |
| `--dir` | string | `""` | Directorio destino. |
| `--non-interactive` | bool | `false` | No pregunta; sin plantilla usa `simple`. |
| `--force` | bool | `false` | Sobrescribe archivos existentes. |

Comportamiento:

- Sin `--template` ni `--mode`: si `--non-interactive`, usa `simple`; si no, pregunta `1) simple` o `2) completo`.
- Si ya existe `rain.toml` y no hay `--force`, avisa y termina con éxito sin sobrescribir.
- `defaultPackage`: minúsculas, solo `a-z0-9`; si el slug empieza por dígito, antepone `app`; si queda vacío, usa `miapp`.
- Plantilla `completo` escribe `mode = "completo"` y estas dependencias:
  - `androidx.activity:activity-compose:1.8.2`
  - `androidx.compose.material3:material3-android:1.5.0-beta01`
  - `io.github.vinceglb:confettikit:0.9.0`
- Siempre escribe `[build] debug = true` en el `rain.toml` generado.

## build

Compila y firma un APK.

```sh
rain build
rain build examples/compose
rain --devlog build --release --allow-debug-signing
```

- Args: máximo 1 directorio.
- Sin argumento: lee `rain.toml` del directorio actual. Si no existe y hay `AndroidManifest.xml` en la raíz o en `src/main/`, compila en layout plano.
- Con `[dir]`: si allí hay `rain.toml`, entra en el directorio y compila; si no, intenta layout plano; si no hay manifest, error de uso con código 2.
- Los flags de empaquetado ganan al `rain.toml`.

| Flag | Tipo | Defecto | Descripción |
|---|---|---|---|
| `--android-jar` | string | `""` | Ruta a `android.jar`; si se omite, se autodetecta. |
| `-r, --release` | bool | `false` | Compila en release con R8. |
| `--allow-debug-signing` | bool | `false` | Permite firmar un release con la keystore de debug. Solo cambia el aviso: sin `[signing]` el release se firma igual con debug y avisa. |
| `--Xbackend-threads` | int | `0` | Hilos del backend de Kotlin. `0` usa todos los núcleos. Un valor negativo es error de uso (código 2). |
| `--native-libs-dir` | string | `""` | Directorio adicional con `<abi>/*.so`. Sin flag se usa `build/jni` si existe. |
| `--exclude-assets` | string slice | `nil` | Rutas de `assets/` que no se empaquetan. Ejemplo: `node` excluye `assets/node`. |
| `--no-native-libs` | bool | `false` | No empaqueta ninguna biblioteca nativa y desactiva el script `[native]`. |
| `--skip-native-build` | bool | `false` | No ejecuta `[native] script`; usa las `.so` existentes y desactiva el script. |

Resolución de `android.jar`, en orden:

1. `--android-jar`.
2. `RAIN_ANDROID_JAR`.
3. `ANDROID_JAR`.
4. `~/.rain/toolchain/android.jar`.
5. `~/android-sdk/android-36/android.jar`.
6. `~/Android/Sdk/platforms/android-36/android.jar`.
7. `$ANDROID_HOME/platforms/android-36/android.jar` y `$ANDROID_SDK_ROOT/platforms/android-36/android.jar`.
8. Cualquier `platforms/*/android.jar` bajo `$ANDROID_HOME`, de la versión más alta a la más baja.

Si no encuentra ninguno, sugiere `rain doctor --fix` y sale con código 2.

## check

Valida tipos sin generar DEX, sin empaquetar y sin firmar.

```sh
rain check
rain check --fast
rain check examples/compose --release
```

- Args: máximo 1 directorio, con la misma resolución de layout que `build`.
- Usa el mismo `android.jar`, classpath y plugin de Compose que `build`.
- Si las fuentes no cambiaron desde la última compilación correcta, no repite el trabajo.
- `--fast`: recompila solo lo modificado y sus dependencias contra las clases ya compiladas. Es más rápido y menos exhaustivo.

| Flag | Tipo | Defecto | Descripción |
|---|---|---|---|
| `--android-jar` | string | `""` | Ruta a `android.jar`; misma autodetección que `build`. |
| `-r, --release` | bool | `false` | Comprueba con la configuración de release. |
| `--fast` | bool | `false` | Chequeo incremental. |
| `--Xbackend-threads` | int | `0` | Hilos del backend de Kotlin. Negativo: error de uso. |

Diferencia con `build`: `check` para tras compilar Java/Kotlin y escribir `.rain-java-hash`; no crea DEX ni APK. `build` continúa con DEX, empaquetado, alineado y firma.

## lint

Ejecuta analizadores estáticos opcionales: ktlint, detekt y PMD.

```sh
rain lint
rain lint --tools ktlint,detekt --fail-on error
rain lint --install
```

| Flag | Tipo | Defecto | Descripción |
|---|---|---|---|
| `--install` | bool | `false` | Descarga ktlint, detekt, PMD y google-java-format en `~/.rain/toolchain` y termina. Ignora el resto de flags de lint. |
| `--tools` | string | `""` | Lista separada por comas: `auto`, `ktlint`, `detekt`, `pmd`. Vacío o `auto` usa los instalados. |
| `--fail-on` | string | `""` | `never`, `warning` o `error`. Vacío equivale a `warning`. |
| `--type-resolution` | bool | `false` | Pasa el classpath a detekt: más avisos y más lento. |

- Args: máximo 1 directorio; por defecto el actual. Si existe `rain.toml` allí, usa `[lint]`; los flags pisan esa configuración.

Comportamiento:

- Solo usa herramientas instaladas. Sin ninguna, avisa, imprime `Instálalos con: rain lint --install` y termina con éxito.
- `--fail-on never` (también `none` u `off`) nunca falla por hallazgos.
- `--fail-on warning` (valor por defecto) falla con hallazgos de severidad `warning` o `error`.
- `--fail-on error` falla solo con errores.
- Si falla, sale con código 1 e indica cuántos avisos superan el nivel.
- La línea base de PMD (`[lint] pmd_baseline` o `pmd-baseline.txt` / `config/pmd-baseline.txt`) oculta avisos ya aceptados.

## fmt

Formatea Kotlin con ktlint y Java con google-java-format.

```sh
rain fmt
rain fmt --check
```

| Flag | Tipo | Defecto | Descripción |
|---|---|---|---|
| `--check` | bool | `false` | No escribe; falla con código 1 si algún fichero necesita formato. |

- Args: máximo 1 directorio.
- Escribe en sitio y lista los ficheros cambiados.
- Necesita ktlint y google-java-format instalados: `rain lint --install`.
- Java usa `[format]` de `rain.toml`; Kotlin toma el estilo de `.editorconfig`.

## doctor

Diagnostica el entorno y, opcionalmente, instala el toolchain.

```sh
rain doctor
rain doctor --profile complex --json
rain doctor --fix --profile complex
rain doctor --install --yes
```

- Args: ninguno.
- Perfiles:
  - `simple` (defecto): Java + recursos, sin Kotlin.
  - `complex`: añade Kotlin y el plugin de Compose.
- Comprueba java, javac, keytool, aapt2, zipalign, zip, d8, apksigner y `android.jar`. En `complex` añade kotlinc y compose-plugin; en Termux, libjansi. ktlint/detekt son opcionales y no bloquean.

| Flag | Tipo | Defecto | Descripción |
|---|---|---|---|
| `--profile` | string | `simple` | `simple` o `complex`. Otro valor: error de uso (código 2). |
| `--json` | bool | `false` | Salida JSON (esquema 2). |
| `--print-install` | bool | `false` | Muestra solo los comandos de instalación que faltan. |
| `--fix` | bool | `false` | Descarga el toolchain propio en `~/.rain` sin root. |
| `--lint` | bool | `false` | Con `--fix`, descarga también ktlint, detekt, PMD y google-java-format. |
| `--ndk` | bool | `false` | Con `--fix`, descarga el NDK gestionado para proyectos con `[native]`. |
| `--install` | bool | `false` | Instala lo que falte: primero toolchain y lint, después paquetes del sistema con apt, apk, pkg, winget o choco. Pide confirmación salvo `--yes`. |
| `--yes` | bool | `false` | Con `--install`, no pide confirmación. |
| `--dry-run` | bool | `false` | Con `--install`, muestra qué haría sin ejecutarlo. |

Comportamiento:

- `--install` implica `--fix` y la descarga de herramientas de lint. Con `--ndk` y sin `--dry-run`, descarga también el NDK.
- Si falta una dependencia obligatoria, sale con código 3 e imprime la lista `Faltan: ...`.
- `--print-install` no oculta el JSON si también se pasa `--json`.

## clean

Borra artefactos generados.

```sh
rain clean
```

- Sin args ni flags.
- Borra `libs/`, `cache/` y el `build/` de cada módulo de `rain.toml` (por defecto `app/build`).
- No borra `.rain-deps/`: las dependencias preparadas se reutilizan.
- En layout plano no borra el `build/` de la raíz.

## deps tree

Muestra las dependencias declaradas y sus transitivas.

```sh
rain deps tree
rain deps tree examples/compose
```

- Args: máximo 1 directorio; por defecto el actual.
- Lee `rain.toml` del directorio indicado.
- Resuelve POMs desde `cache/` y descarga los que falten desde los repositorios configurados.
- Imprime cada dependencia declarada y, debajo, sus transitivas. Un error de resolución se muestra en el árbol y no aborta las demás.

## gradle

Importa un proyecto Gradle y genera su `rain.toml`.

```sh
rain gradle
rain gradle ../proyecto-gradle
rain gradle ../proyecto-gradle -o rain.toml --force
```

| Flag | Tipo | Defecto | Descripción |
|---|---|---|---|
| `-o, --output` | string | `""` → `<proyecto>/rain.toml` | Fichero de salida. |
| `--force` | bool | `false` | Sobrescribe el `rain.toml` existente. |

- Args: máximo 1 directorio del proyecto Gradle; por defecto el actual. `-o` decide dónde se escribe el `rain.toml`.

Qué importa:

- `namespace`, `applicationId`, minSdk, targetSdk, versionCode, versionName, javaTarget.
- Dependencias de `implementation`, `api`, `debugImplementation`, `releaseImplementation`, BOMs (`platform(...)`) y alias de `libs.versions.toml`.
- Versiones calculadas con `Regex(...).find(file(...).readText())`.
- Annotation processors de `kapt`. Los de `ksp` se ignoran: rain no soporta KSP.
- sourceSets, resValue, applicationIdSuffix y tareas Copy conectadas a preBuild.
- Módulos de la raíz, incluido `include(":")`.
- Product flavors: elige el primero y lo escribe en `[build] flavor`.
- Dependencias de proyecto locales: se omiten con un aviso, porque rain no compila módulos de librería.

El `rain.toml` generado usa `mode = "completo"` y `[build] debug = true`. Se escribe en la raíz del proyecto Gradle salvo `--output`.

## version

```sh
rain version
```

Sin args. Imprime versión, commit, fecha de build, versión de Go y plataforma.

## Variables de entorno

| Variable | Efecto |
|---|---|
| `RAIN_ANDROID_JAR` | Fuerza `android.jar`; prioridad sobre la autodetección y sobre `ANDROID_JAR`. |
| `ANDROID_JAR` | Candidato a `android.jar` después de `RAIN_ANDROID_JAR`. |
| `ANDROID_HOME`, `ANDROID_SDK_ROOT` | Buscan `platforms/android-36/android.jar` y otras plataformas bajo `platforms/`. |
| `RAIN_JAVA_MAX_HEAP` | Heap máximo de las JVM que lanza Rain (`d8`, `apksigner`, `kotlinc`, R8). |
| `RAIN_JAVA_OPTS` | Opciones extra para esas JVM. |
| `JAVA_OPTS`, `JAVA_TOOL_OPTIONS`, `JDK_JAVA_OPTIONS` | Si contienen `-Xmx`, Rain no inyecta su propio heap. |
| `RAIN_GOMEMLIMIT` | Límite de memoria del runtime de Go. `auto` lo calcula. Prioridad sobre `GOMEMLIMIT`. |
| `RAIN_GOGC` | Porcentaje de GC del runtime de Go. Prioridad sobre `GOGC`. |
| `RAIN_RELEASE_D8` | Con cualquier valor no vacío, el release usa D8 sin shrink ni ofuscación en lugar de R8. |
| `COMPOSE_PLUGIN` | Ruta explícita a `compose-compiler-plugin.jar`. |
| `JB_ANNOTATIONS` | Ruta explícita a `annotations.jar` de JetBrains para R8. |
| `KOTLIN_HOME` | Raíz de Kotlin para localizar `kotlin-stdlib` y jars auxiliares; si falta, Rain usa el toolchain de `~/.rain`. |
| `KOTLIN_STDLIB` | Ruta explícita a `kotlin-stdlib.jar`; tiene prioridad sobre la búsqueda en `KOTLIN_HOME`. |
| `ANDROID_NDK_HOME`, `ANDROID_NDK_ROOT` | NDK preferido. Si no son utilizables, Rain busca el gestionado y los del SDK. |
| `SOURCE_DATE_EPOCH` | Timestamp fijo de las entradas ZIP para builds reproducibles. |
| `PREFIX` | Ruta de Termux; añade `-J-Dlibrary.jansi.path=$PREFIX/lib/jansi` a kotlinc. |
| `NO_COLOR` | Desactiva colores ANSI. |
| `RAIN_COMPOSE_IT` | Solo tests: activa el test de integración caro de Compose. |

## Toolchain que gestiona Rain

Todo vive en `~/.rain`:

- `bin/`: lanzadores de `d8`, `apksigner`, `zipalign`, `aapt2` y, en perfil complex, `kotlinc`.
- `toolchain/`: R8 9.5.28, build-tools 36 (apksigner, aapt2, zipalign), `android.jar` API 36, Kotlin 2.4.21, NDK r27c y herramientas de lint.
- `store/v1/`: artefactos Maven compartidos entre proyectos.
- `debug.keystore`: keystore de debug estable.

Herramientas opcionales: ktlint 1.8.0, detekt 1.23.8, PMD 7.29.0, google-java-format 2.0.0.
