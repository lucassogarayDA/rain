# Flujo de build

Todo lo de este documento sale de `internal/build/pipeline.go`, `internal/build/*.go`, `internal/cli/build.go`, `internal/cli/check.go`, `internal/gradle/*.go` y `internal/toolchain/toolchain.go`.

## Layouts

Rain usa uno de dos layouts:

- **Con `rain.toml`**: `modules` declara los módulos. Si está vacío se compila un módulo `app` en `app/`. La raíz de fuentes es `app/src/main` cuando existe `app/src/main/AndroidManifest.xml`; si no, el propio directorio del módulo.
- **Plano**: sin `rain.toml` válido. Hay `AndroidManifest.xml` en la raíz o en `src/main/`. La raíz de fuentes es la misma regla: `src/main` si el manifest está allí, si no la raíz.

`rain build` sin argumento lee `rain.toml` del directorio actual y cae a layout plano si no existe. `rain build <dir>` entra en ese directorio si tiene `rain.toml`; si no, intenta layout plano; si tampoco hay manifest, es error de uso (código 2).

`rain clean` no borra el `build/` de la raíz en layout plano. Solo borra `libs/`, `cache/` y el `build/` de cada módulo declarado.

## Etapas del pipeline

`build.Run` ejecuta esto en orden:

1. Valida `java_target` (`8`, `11`, `17`, `21` o `0` automático) y aplica defaults: `min_sdk 21`, `target_sdk 36`, `version_code 1`, `version_name 1.0`. Si el package sigue vacío, lo lee del `AndroidManifest.xml`; si tampoco, falla.
2. Crea `build/` y ejecuta `prepareNative` si hay `[native]`.
3. Prepara assets (`exclude_assets`, `[[assets.copy]]`), copias de recursos (`[[resources.copy]]`) y `resValue` de la variante. Calcula un hash con assets, recursos, manifests de librerías y variante. Si coincide y existe `base.apk`, reutiliza el APK base y se salta `aapt2`.
4. Compila cada directorio de recursos por separado con `aapt2 compile` y los fusiona en `build/res`. Los directorios posteriores sobrescriben los `.flat` del mismo nombre, igual que el overlay de Gradle. La variante (`[build] flavor`) se compila aparte y sobrescribe `src/main`.
5. Procesa el manifest: sustituye `${applicationId}`, `${versionName}` y marcadores parecidos, añade el atributo `package` si falta, fusiona los manifests de las AAR y aplica `application_id_suffix` con `--rename-manifest-package`. Después `aapt2 link` genera `base.apk` y `R.java`.
6. Genera `BuildConfig.java` con `DEBUG`, `APPLICATION_ID`, `BUILD_TYPE`, `VERSION_CODE`, `VERSION_NAME`.
7. Ejecuta kapt si hay fuentes Kotlin y `[kapt] processors`.
8. Compila con `javac` y `kotlinc`. Si alguna fuente importa `androidx.compose`, añade el plugin de Compose y fuerza JVM 11 como mínimo. El Java generado (`R.java`, `BuildConfig.java`) se compila primero.
9. Si es `rain check`, para aquí y escribe `.rain-java-hash`. No genera DEX ni APK.
10. Prepara las clases de la app y los jars de dependencias. En debug separa DEX: la app va en `classes.dex` y las dependencias en `classes2.dex`, `classes3.dex`…, cacheadas en `build/dexdeps/`. En release pasa R8 una sola vez.
11. Empaqueta el APK con timestamps ZIP fijos (build reproducible), lo alinea con `zipalign` y lo firma con `apksigner`.
12. Verifica siempre con `apksigner verify --print-certs`. Después crea la copia descriptiva y deja la ruta estable.

## Cachés y marcas

| Ruta | Contenido |
|---|---|
| `cache/` | POMs y `.rain-resolved-*.json` de la resolución de dependencias. |
| `.rain-deps/` | AAR/JAR preparados y `.rain-deps.json`. `rain clean` no lo borra. |
| `build/dexdeps/` | DEX de dependencias en debug y `.rain-dex-deps-hash`. |
| `build/genclasses/` | Java generado cacheado y `.rain-gen-hash`. Prefijo `rain-gen-v1`. |
| `build/.rain-res-hash` | Hash de recursos y assets. Si cambia, se rehace el APK base. |
| `build/.rain-java-hash` | Las fuentes actuales compilan sin errores. La escribe también `rain check`. |
| `build/.rain-dex-hash` | El `classes.dex` de la app corresponde a esas fuentes. Solo la escribe un build completo. |
| `build/.rain-dex-deps-hash` | El DEX de dependencias corresponde al classpath actual. |
| `build/.rain-sources-stamp` | Fecha de la última compilación correcta; la usa `check --fast`. |
| `build/.rain-native-hash` | Hash de entradas nativas; evita repetir el script. |

`rain check --fast` recompila solo los ficheros modificados y sus dependencias contra las clases ya compiladas. Es más rápido, pero puede no detectar errores en ficheros no recompilados.

## Salidas

Cada build deja dos rutas en el directorio de build del módulo (por defecto `app/build/`):

- Ruta estable: `app-debug.apk` o `app-release.apk`.
- Copia descriptiva: `<nombre>-<versión>-<abi>.apk` o `<nombre>-<versión>-<abi>-release.apk`.

La ABI sale de `lib/<abi>/*.so`. Sin código nativo es `universal`. Con las cuatro ABIs habituales (`arm64-v8a`, `armeabi-v7a`, `x86`, `x86_64`) también es `universal`. El nombre se sanea: se conservan `[A-Za-z0-9._-]` y el resto pasa a `-`.

En release se imprime la ruta de `build/mapping.txt`.

## Firma

- **Debug**: usa `~/.rain/debug.keystore`. Si no existe, la genera con `keytool`. Alias `androiddebugkey`, contraseña `android`. Si no se puede escribir en `~/.rain`, usa `build/debug.keystore`.
- **Release con `[signing]`**: exige `store_file` existente y `key_alias`. Si `key_password` está vacío, reutiliza `store_password`.
- **Release sin `[signing]`**: avisa y firma con la keystore de debug. `--allow-debug-signing` no bloquea ni habilita nada; solo cambia el texto del aviso.

`RAIN_RELEASE_D8` no vacío hace que release use D8 sin shrink ni ofuscación en lugar de R8.

## Verificar un APK

```sh
java -jar ~/.rain/toolchain/apksigner.jar verify --verbose \
  examples/compose/app/build/app-debug.apk
```

El pipeline ya ejecuta `apksigner verify --print-certs` y falla si el APK firmado no pasa.

## Errores comunes

| Mensaje o síntoma | Causa |
|---|---|
| `no se encontró AndroidManifest.xml en <ruta>` | Layout mal detectado o `[sources] manifest` apunta a otro sitio. |
| `no se pudo determinar el package desde AndroidManifest.xml` | Sin `[project] package`, `[build] application_id`, `app.properties` ni `package` en el manifest. |
| `signing.store_file no existe: <ruta>` | `[signing]` mal configurado. |
| `signing.key_alias vacío en rain.toml` | Falta el alias. |
| `java_target N no válido: usa uno de 8 11 17 21` | Valor de `[build] java_target` fuera de la lista. |
| `el APK firmado no pasa apksigner verify` | Firma corrupta o keystore incompatible. |
| `el script nativo terminó pero no generó .so en ...` | El script `[native]` no dejó bibliotecas en las salidas esperadas. |
| Falta `android.jar` | `build`/`check` salen con código 2 y sugieren `rain doctor --fix`. |

## Límites al importar desde Gradle

`rain gradle` lee el proyecto y escribe `rain.toml`. Lo que no puede representar:

- **KSP**: los processors de `ksp` se ignoran. Rain no soporta KSP; solo kapt.
- **Módulos de librería locales**: las dependencias `project(":modulo")` se omiten con un aviso. Rain no compila módulos de librería como parte de otro build.
- **Product flavors**: elige el primero y lo escribe en `[build] flavor`.
- **Versiones calculadas**: resuelve expresiones simples como `Regex(...).find(file(...).readText())` y alias de `libs.versions.toml`, pero no evalúa lógica arbitraria de Gradle.
- **Tareas Gradle arbitrarias**: solo importa tareas Copy conectadas a `preBuild`, además de `resValue`, `applicationIdSuffix`, `sourceSets` y BOMs.
- **Build logic incluida**: entiende builds incluidos y convention plugins, pero no ejecuta Gradle.

El `rain.toml` generado usa `mode = "completo"` y `[build] debug = true`.
