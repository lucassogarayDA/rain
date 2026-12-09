# rain.toml

Esquema tomado de `internal/config/config.go`. El parseo es estricto: `DisallowUnknownFields` hace fallar cualquier clave desconocida. El error siempre añade esta pista:

```text
(las claves raíz mode/dependencies/modules deben ir ANTES de cualquier cabecera [tabla])
```

## Regla de orden

En TOML, todo lo que sigue a una cabecera `[tabla]` pertenece a esa tabla. Por eso las claves raíz de `rain.toml` deben escribirse antes de la primera tabla:

```toml
mode = "completo"
dependencies = ["androidx.activity:activity-compose:1.8.2"]
modules = [{ name = "app", path = "app" }]

[project]
name = "MiApp"
package = "com.rain.miapp"
```

Si `dependencies` aparece después de `[build]`, el decoder intenta meterla dentro de `build` y falla. `[[modules]]`, `[[assets.copy]]`, `[[resources.copy]]` y `[[variants.*.res_values]]` son arrays de tablas y se escriben con doble corchete.

## Claves raíz

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `mode` | string | `""` | `simple` o `completo`. Solo `completo` resuelve el cierre transitivo de los POMs; vacío se comporta como `simple`. No cambia el resto del pipeline. |
| `dependencies` | array de string | vacío | Coordenadas Maven `grupo:artefacto:versión`. En `simple` se preparan tal cual. En `completo` se resuelve el cierre transitivo, se deduplica y gana la versión más alta. |
| `modules` | array de tablas | vacío → `app`/`app` | Módulos a compilar. Cada uno tiene `name` y `path`. Si está vacío se compila un único módulo `app` en `app/`. |

Coordenadas `local:`: `local:artifacto:versión` busca el archivo en `native/artifacto-versión.aar` o `.jar` y lo copia a la caché. No se consulta Maven.

## [project]

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `name` | string | `""` | Nombre de la app. Se usa en el nombre descriptivo del APK. Si está vacío, se usa el nombre del directorio del módulo. |
| `package` | string | `""` | Package/namespace por defecto. Si está vacío se usa `[build] application_id`, luego `app.properties` y por último el `package` del manifest. Sin ninguno, el build falla. |
| `version` | string | `""` | Fallback de `[build] version_name`. Si tampoco existe, se usa `1.0`. |

## [build]

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `debug` | bool | `false` | Se parsea, pero el pipeline no lo usa. La variante release se activa con `--release`. `init` y `gradle` escriben `true`. |
| `min_sdk` | int | `0` → `21` | API mínima. Se pasa a `aapt2 link` y a R8 (`--min-api`). |
| `target_sdk` | int | `0` → `36` | API objetivo. Si queda por debajo de `min_sdk`, se sube a `min_sdk`. |
| `version_code` | int | `0` → `1` | `versionCode` del APK. |
| `version_name` | string | `""` | `versionName` del APK. Fallback: `[project] version`, luego `1.0`. |
| `application_id` | string | `""` | Id de aplicación. Solo se usa como fallback si `[project] package` está vacío. |
| `java_target` | int | `0` → `17` | Bytecode de Java/Kotlin. Valores válidos: `8`, `11`, `17`, `21`. `0` significa automático. Un valor inválido falla. |
| `flavor` | string | `""` | Variante de producto. Añade `app/src/<flavor>/java`, `kotlin` y `res` a `src/main`. El nombre se valida y no puede salir del módulo. |
| `native_libs_dir` | string | `""` | Directorio adicional con `<abi>/*.so`, relativo a la raíz del proyecto. Sin valor se usa `build/jni` si existe. |
| `exclude_assets` | array de string | vacío | Rutas relativas a `assets/` que no se empaquetan. `node` excluye `assets/node` y su contenido. |
| `no_native_libs` | bool | `false` | Descarta todas las `.so` del APK y desactiva el script `[native]`. |
| `proguard_files` | array de string | vacío | Reglas R8/ProGuard adicionales, relativas a la raíz del proyecto. Se aplican en release junto a las reglas base y los consumer-rules de los AAR. |
| `debug_dependencies` | array de string | vacío | Dependencias solo de debug (equivalente a `debugImplementation`). Se excluyen en release. |
| `release_dependencies` | array de string | vacío | Dependencias solo de release (equivalente a `releaseImplementation`). Se excluyen en debug. |
| `exclude_sources` | array de string | vacío | Globs o prefijos relativos a la raíz del proyecto que no se compilan: tests, herramientas de host, etc. `**` cruza directorios. |

## [kapt]

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `processors` | array de string | vacío | Artefactos de annotation processors, en formato `grupo:artefacto:versión`. Se resuelven con su cierre transitivo en `.rain-kapt`. |
| `options` | array de string | vacío | Opciones `clave=valor`; se pasan al processor como `-Aclave=valor`. |

kapt solo se ejecuta si hay fuentes Kotlin y processors declarados. Genera stubs Java, ejecuta los processors y compila el Java generado. Si detecta el processor de Hilt (`hilt-compiler`), reescribe las clases anotadas para heredar de su clase base.

## [signing]

La tabla es opcional (`*Signing`). Solo se aplica a release.

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `store_file` | string | `""` | Keystore. Debe existir; si está vacío o no existe, el build falla. |
| `store_password` | string | `""` | Contraseña del almacén. No se valida que esté vacía. |
| `key_alias` | string | `""` | Alias de la clave. Si está vacío, el build falla. |
| `key_password` | string | `""` | Contraseña de la clave. Si está vacía, se reutiliza `store_password` (habitual en PKCS12). |

Sin `[signing]`, un release se firma con la keystore de debug y avisa. `--allow-debug-signing` no bloquea ni habilita nada: solo cambia el texto del aviso.

## [repositories]

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `extra` | array de string | vacío | URLs de repositorios Maven adicionales. Google Maven y Maven Central siempre están. JitPack se añade solo para grupos `com.github.*` o `io.github.*`. Los extras van al final y se deduplican. |

## [lint]

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `tools` | array de string | vacío | Analizadores: `auto`, `ktlint`, `detekt`, `pmd`. Vacío o `auto` usa los instalados. Un nombre desconocido es error de uso. |
| `fail_on` | string | `""` → `warning` | `never`/`none`/`off` no falla; `warning` falla con warning o error; `error` falla solo con errores. |
| `type_resolution` | bool | `false` | Pasa el classpath a detekt. Detecta más, pero es más lento y puede fallar con algunas versiones. |
| `pmd_ruleset` | string | `""` | Ruleset propio de PMD, relativo a la raíz del proyecto. Sin valor busca `pmd-ruleset.xml` o `config/pmd-ruleset.xml`. |
| `pmd_baseline` | string | `""` | Línea base de PMD, relativa a la raíz. Sin valor busca `pmd-baseline.txt` o `config/pmd-baseline.txt`. |

## [format]

Solo afecta a Java; Kotlin usa `.editorconfig` mediante ktlint.

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `java_style` | string | `""` → `aosp` | `google` (2 espacios) o `aosp` (4 espacios). |
| `java_line_length` | int | `0` → `120` | Columna máxima. |
| `java_skip_imports` | bool | ausente → `true` | `true` conserva orden y no elimina imports; `false` deja que google-java-format los ordene. Es un puntero: ausente y `true` son equivalentes. |
| `java_files` | array de string | vacío | Rutas o globs relativos a la raíz del proyecto. Vacío formatea todos los `.java` del módulo. |
| `java_exclude` | array de string | vacío | Patrones excluidos; tienen prioridad sobre `java_files`. Un patrón con `!` en `java_files` también excluye. |

Los globs admiten `*` (sin cruzar `/`), `?` y `**` (cruza directorios).

## [assets]

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `copy` | array de tablas | vacío | Reglas de copia ejecutadas antes de compilar recursos. Cada regla usa los campos de `AssetCopy`. |

Campos de cada `[[assets.copy]]`:

| Campo | Tipo | Defecto | Significado |
|---|---|---|---|
| `from` | string | requerido | Origen, relativo a la raíz del proyecto. Si no existe, avisa y omite la regla. |
| `to` | string | requerido | Destino, relativo a la raíz del proyecto. Debe quedar dentro de `assets/` del módulo. |
| `include` | array de string | vacío | Globs de inclusión; sin ellos se copia todo. |
| `exclude` | array de string | vacío | Globs de exclusión. |
| `replace` | bool | `false` | Borra el contenido previo del destino antes de copiar. |

`exclude_assets` manda también sobre las copias: una regla que rellena una ruta excluida se omite.

## [resources]

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `copy` | array de tablas | vacío | Reglas de copia previas a `aapt2 compile`, equivalentes a tareas Copy de Gradle conectadas a preBuild. |

Campos de cada `[[resources.copy]]`:

| Campo | Tipo | Defecto | Significado |
|---|---|---|---|
| `from` | string | requerido | Origen, relativo a la raíz. Puede ser un directorio o un fichero suelto. |
| `to` | string | requerido | Destino dentro de un directorio de recursos del módulo. Si no lo está, avisa y omite la regla. |
| `include` | array de string | vacío | Globs de inclusión. |
| `exclude` | array de string | vacío | Globs de exclusión. |

## [sources]

Todas las rutas son relativas al módulo (`app/` por defecto), salvo `manifest` absoluto. Vacío conserva la detección automática del layout.

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `manifest` | string | `""` | AndroidManifest alternativo. Si es relativo, se resuelve contra el módulo. |
| `java_dirs` | array de string | vacío | Directorios de fuentes Java. Sin valor se recorre la raíz de fuentes detectada. |
| `kotlin_dirs` | array de string | vacío | Directorios de fuentes Kotlin. |
| `res_dirs` | array de string | vacío | Directorios de recursos. Sin valor se usa `src/main/res` o `res/` en layout plano. |
| `assets_dirs` | array de string | vacío | Directorios de assets. Con varios, el último gana en colisión. |

## [variants.debug] y [variants.release]

`[variants]` está fuera de `[build]` porque allí `debug` ya es el booleano de depuración. `--release` elige `variants.release`; sin flag se usa `variants.debug`.

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `application_id_suffix` | string | `""` | Sufijo del id. Se aplica con `--rename-manifest-package` y en `BuildConfig.APPLICATION_ID`. No cambia el package de `R.java`. |
| `res_values` | array de tablas | vacío | Valores `resValue` de la variante. Cada uno tiene `type`, `name` y `value`; tipo y nombre deben ser identificadores válidos. Se generan en `values/` y sobrescriben los del proyecto. |

## [native]

| Clave | Tipo | Defecto | Significado y efecto |
|---|---|---|---|
| `script` | string | `""` | Script de build nativo, relativo a la raíz del proyecto. Se ejecuta antes de recursos y compilación. |
| `inputs` | array de string | vacío | Entradas del hash nativo. Sin valor se usan el script, `native/` y `third_party/` si existen. |
| `outputs` | array de string | vacío | Directorios donde deben quedar `.so`. Sin valor se comprueban `app/src/main/jniLibs`, `jniLibs` del módulo, `build/jni` y `native_libs_dir`. |

El script se ejecuta desde la raíz del proyecto con `ANDROID_NDK_HOME` y `ANDROID_NDK_ROOT` apuntando al NDK, y el `bin/` de LLVM del NDK delante del `PATH`. Si termina bien pero no hay `.so` en las salidas, falla. El hash se guarda en `build/.rain-native-hash`.

## app.properties (fallback)

Solo se usa cuando falta el valor en `rain.toml`. Se lee en la raíz del módulo (`app/app.properties`) y, en layout plano, en la raíz del proyecto. Formato `clave=valor`, líneas `#` ignoradas.

| Clave | Tipo | Efecto |
|---|---|---|
| `package` | string | Fallback de package. |
| `minSdk` | int | Fallback de `min_sdk`. |
| `targetSdk` | int | Fallback de `target_sdk`. |
| `versionCode` | int | Fallback de `version_code`. |
| `versionName` | string | Fallback de `version_name`. |
| `javaTarget` | int | Fallback de `java_target`. |
| `name` | string | Solo layout plano: nombre de la app. Sin él se usa el nombre del directorio. |

Precedencia efectiva:

1. `rain.toml`.
2. `app.properties`.
3. Defaults de Rain.
4. Para el package, si sigue vacío, el `package` del `AndroidManifest.xml`.

Defaults finales: `min_sdk 21`, `target_sdk 36`, `version_code 1`, `version_name 1.0`, `java_target 17`.

## Ejemplos válidos

Mínimo:

```toml
[project]
name = "MiApp"
package = "com.rain.miapp"
version = "1.0"
```

Compose con modo completo:

```toml
mode = "completo"
dependencies = [
  "androidx.activity:activity-compose:1.8.2",
  "androidx.compose.material3:material3-android:1.5.0-beta01",
  "io.github.vinceglb:confettikit:0.9.0",
]

[project]
name = "MiApp"
package = "com.rain.miapp"
version = "1.0"

[build]
min_sdk = 21
target_sdk = 36
java_target = 17
```

Firma release y kapt:

```toml
mode = "completo"
dependencies = ["androidx.activity:activity-compose:1.8.2"]

[project]
name = "MiApp"
package = "com.rain.miapp"

[kapt]
processors = ["com.google.dagger:hilt-compiler:2.60.1"]
options = ["dagger.fastInit=enabled"]

[signing]
store_file = "release.keystore"
store_password = "secreto"
key_alias = "release"
key_password = "secreto"

[variants.release]
application_id_suffix = ""
```

Módulos, sourceSets y copias:

```toml
mode = "completo"
modules = [
  { name = "app", path = "app" },
  { name = "wear", path = "wear" },
]

[[assets.copy]]
from = "web/dist"
to = "app/src/main/assets/web"
include = ["**/*.js", "**/*.html"]
exclude = ["**/*.map"]
replace = true

[[resources.copy]]
from = "config/res/values"
to = "app/src/main/res/values"

[sources]
manifest = "app/src/main/AndroidManifest.xml"
java_dirs = ["app/src/main/java"]
kotlin_dirs = ["app/src/main/kotlin"]
res_dirs = ["app/src/main/res"]
assets_dirs = ["app/src/main/assets"]
```

`modules` como array de tablas al final también es válido:

```toml
[project]
name = "MiApp"
package = "com.rain.miapp"

[[modules]]
name = "app"
path = "app"
```

## Claves parseadas pero sin efecto

- `[build] debug`: se lee y se escribe, pero el pipeline no lo consulta. La variante se decide con `--release`.
