# Rain Installer: diseño técnico

> Estado: propuesta de arquitectura. Este documento no describe una implementación disponible.
> Alcance: definir el instalador antes de publicar scripts o comandos de instalación.

## Objetivo

Permitir instalar y actualizar Rain con un flujo sencillo, reproducible y verificable, con prioridad para Termux en Android ARM64. El instalador debe funcionar independientemente del compilador y no debe introducir dependencias innecesarias.

## Decisión de arquitectura

Separar dos responsabilidades:

1. **Rain Installer**: instala, actualiza, selecciona versiones y desinstala el binario de Rain.
2. **Rain Toolchain Manager** (etapa posterior): administra herramientas externas necesarias para compilar proyectos Android, como Java, Kotlin, AAPT2, D8/R8, zipalign y apksigner.

La primera versión del instalador no debe intentar administrar toda la toolchain. Esas herramientas tienen distintos orígenes, licencias, ciclos de versión y mecanismos de distribución. Mezclar ambas tareas aumentaría el riesgo y la complejidad.

## Comportamiento esperado

- Detectar sistema operativo, arquitectura y entorno (incluido Termux).
- Consultar las versiones publicadas de Rain y seleccionar un artefacto compatible.
- Permitir elegir un canal: `stable`, `beta` o `nightly`.
- Descargar a un directorio temporal y verificar el artefacto antes de instalarlo.
- Instalar sin privilegios de administrador por defecto.
- No sobrescribir archivos ajenos ni borrar configuraciones del usuario.
- Actualizar de forma atómica: conservar la versión anterior hasta validar la nueva.
- Mostrar instrucciones claras si el directorio de instalación no está en `PATH`.
- Informar qué se instaló, dónde y cómo comprobarlo.

## Plataformas y prioridades

Orden propuesto, sujeto a pruebas reales:

1. Termux / Android ARM64.
2. Linux ARM64 y x86_64.
3. Otras arquitecturas y sistemas cuando exista CI y cobertura de pruebas.

No anunciar compatibilidad con una plataforma hasta que sus artefactos se generen y prueben en CI o en un entorno representativo. La compatibilidad ARMv7 indicada actualmente en el README debe verificarse por separado antes de decidir si continúa soportada.

## Seguridad de distribución

- Publicar artefactos versionados en Releases.
- Generar un manifiesto de checksums SHA-256 por release.
- Firmar el manifiesto o los artefactos y verificar la firma con una clave pública de confianza incluida en el instalador.
- Fijar versiones y evitar descargar binarios desde URLs arbitrarias.
- Usar HTTPS y fallar de forma cerrada ante errores de verificación.
- No ejecutar el binario descargado antes de completar las verificaciones.
- No enviar contraseñas, tokens ni datos del usuario a servicios externos.
- Mantener el instalador pequeño, auditable y con dependencias mínimas.

Un checksum descargado junto al binario ayuda a detectar corrupción, pero por sí solo no autentica al publicador. La verificación de firma es un requisito para una distribución segura.

## Diseño de comandos

Interfaz objetivo, todavía no implementada:

| Comando | Responsabilidad |
| --- | --- |
| `rain self-update` | Actualizar el propio Rain |
| `rain version` | Mostrar versión, canal y plataforma |
| `rain doctor` | Diagnosticar instalación y dependencias |
| `rain toolchain list` | (Futuro) Mostrar herramientas administradas |
| `rain toolchain install` | (Futuro) Instalar una herramienta compatible |

La instalación inicial puede usar un bootstrapper independiente. No se debe añadir `rain install` al CLI hasta decidir si ese comando pertenece al bootstrapper o al binario ya instalado.

## Flujo de instalación previsto

1. Detectar plataforma y arquitectura.
2. Resolver una versión explícita o la última del canal seleccionado.
3. Descargar el artefacto y su manifiesto firmado.
4. Verificar firma, checksum, formato y compatibilidad.
5. Instalar en una ubicación elegida por el usuario.
6. Validar que el binario puede ejecutarse.
7. Confirmar la instalación y explicar cómo actualizar o desinstalar.

Si cualquier paso falla, limpiar los archivos temporales y conservar intacta la instalación anterior.

## Requisitos para considerar lista la primera versión

- [ ] Pipeline de CI que compile artefactos reproducibles para cada plataforma soportada.
- [ ] Releases versionadas con nombres de artefacto estables.
- [ ] Manifiestos SHA-256 y firma verificable.
- [ ] Instalación sin privilegios de administrador por defecto.
- [ ] Actualización atómica y recuperación ante fallos.
- [ ] Pruebas de instalación, actualización, downgrade/rollback y desinstalación.
- [ ] Pruebas en Termux ARM64.
- [ ] Documentación de privacidad, rutas y cambios realizados.
- [ ] No modificar `rain.toml`, proyectos ni datos del usuario durante la instalación.

## Fuera del alcance inicial

- Administrar automáticamente todos los paquetes de Termux.
- Descargar SDKs Android completos.
- Instalar herramientas desde repositorios no verificados.
- Modificar archivos de shell sin consentimiento.
- Ejecutar scripts remotos directamente sin permitir inspección.

## Próximos pasos

1. Añadir CI de compilación y pruebas por plataforma.
2. Definir el formato y nombres de los artefactos de Release.
3. Elegir el mecanismo de firma y gestionar la clave pública.
4. Implementar el bootstrapper para Termux ARM64.
5. Probarlo en un entorno limpio antes de documentar un comando de instalación pública.
