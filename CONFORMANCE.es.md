> Traducción comunitaria (borrador) — Política P2-002 de NTARI, Difusión Multilingüe Global. Fuente: CONFORMANCE.md (original en inglés, instantánea del 2026-12-31). Borrador comunitario asistido por máquina, pendiente de revisión por mantenedores regionales conforme a P2-002 §3.1. Las especificaciones técnicas centrales permanecen en inglés conforme a §2.2.
>
> ¿Encontraste un error en esta traducción? Tu corrección es una contribución
> bienvenida y valorada: haz un fork del repositorio y abre un pull request en
> <https://github.com/NTARI-RAND/SoHoLINK>.

> **El original en inglés es normativo.** Esta traducción se ofrece para lectura, no para interpretación: donde difiera de `CONFORMANCE.md`, rige el inglés. Las palabras clave normativas (MUST, MUST NOT, SHOULD, SHOULD NOT, MAY), los nombres de campos, las etiquetas y los identificadores se mantienen en inglés porque constituyen el contrato de conformidad.

# Conformidad — Arquitectura de Doble Faz (Janus-Facing Architecture)

La autodescripción del repositorio en los propios términos de la arquitectura, expuesta **antes** de cualquier cosa específica del producto o del despliegue, según la regla de orden de la arquitectura. Cada afirmación de conformidad está vinculada al mecanismo y a la verificación que la hacen cumplir, o bien se etiqueta como suplencia. La prosa no vinculada es marketing.

La arquitectura es la **Arquitectura de Doble Faz (JFA)** — el documento unificado de arquitectura de NTARI, documentación libre bajo el común AGPL-3.0 del proyecto. Nombra roles, nunca productos; este repositorio declara qué rol desempeña.

## Declaración de rol

SoHoLINK es el **coordinador** de un **sustrato** de JFA: orquestación del lado de los nodos — reconocimiento de nodos mediante listados de capacidades, emparejamiento y programación, el ciclo de vida del empleo, declaraciones de tarifas, liquidación en dinero fiat, gestión de disputas — y federación de frontends. El coordinador es un **rol intercambiable**: cualquier implementación conforme puede reemplazarlo, y un frontend puede ejecutar el suyo propio o emparejar directamente con los nodos. La garantía del sustrato a la que sirve: **coordinación sobre infraestructura que los participantes pueden poseer — sin ningún punto de estrangulamiento de alojamiento que no pueda eliminarse.**

| Término de este repositorio | Rol en la arquitectura |
|---|---|
| Coordinador (este repositorio) | el coordinador: orquestación del lado de los nodos, intercambiable, reemplazable |
| Frontend (Cloudy y otros) | un frontend: la aplicación de cara a los miembros; donde viven los miembros y la economía de miembros |
| Nodo | infraestructura propiedad de los participantes |
| Tabla `participants`, portal, agente | **superficies de miembros transitorias** — capacidades propiedad del frontend alojadas aquí a la espera de su migración, etiquetadas como tales en CLAUDE.md |

## Invariantes y sus vínculos

| Invariante (arquitectura) | Mecanismo aquí | Verificación |
|---|---|---|
| **Las personas nunca aparecen en el canal** | A largo plazo, el coordinador no modela personas: las contrapartes son frontends y nodos; la identidad en el canal es identidad de carga de trabajo (SPIFFE NodeID) mediante `sohocloud-protocol`. Un nodo que registra un operador (`POST /operators/nodes`, migración 030) no lleva ninguna persona en absoluto: ni participante, ni nombre de host, ni país, ni región, ni coordenadas — la restricción `nodes_exactly_one_owner` de la base de datos rechaza cualquiera de ellos en una fila propiedad de un operador, y el cuerpo de la solicitud rechaza cualquier campo que no sea el ID del nodo, la clave y el algoritmo | Protocolo consumido en una etiqueta publicada; las superficies transitorias con personas están etiquetadas, no negadas; `TestMigration030_ExactlyOneOwner`, `TestRegisterOperatorNode_PersonFreeAndKeyed`, `TestRegisterOperatorNode_BadInput_400` |
| **Identidad única de participante** | Una sola tabla `participants` (migración 011) — no existe ninguna división proveedor/consumidor en el esquema ni en el código | Esquema; una búsqueda con grep de `providers`/`consumers` solo devuelve el historial de migraciones |
| **Legibilidad de las tarifas** | Las tarifas existen solo como mensajes `FeeDeclaration` firmados por el coordinador — con autoría, legibles, impugnables | Paquete `fees/` del protocolo + SPEC |
| **El fiat sigue siendo fiat; el crédito se queda en casa** | La liquidación es puramente en dinero fiat (Stripe Connect); sin tokens, sin billeteras; estrictamente separada del crédito emitido por los miembros de cualquier frontend | Invariante de CLAUDE.md; el paquete de pagos solo toca Stripe |
| **Sin asimetría de información** | Precios, medición y ganancias visibles para todos los participantes | Superficies del portal; tablas de medición |
| **Legibilidad de la colocación** | La verificación previa de cómputo comparte con el envío la validación de imágenes y los predicados del registro; el portal consulta el registro en vivo a través de la API privada; devuelve razones agregadas de primer fallo, sin identificadores de nodo ni de propietario; los nodos propios permanecen excluidos | `TestMatchExplanationUsesPlacementFilters`, `TestMatchExplanationHidesOwnAndExcludedNodes`, `TestJobCheckRendersRealEligibilityWithoutIdentities`, `TestPreflightThroughInternalClient` |
| **Superficie de gobernanza separada** | Portal de administración en un puerto separado y solo local, nunca expuesto públicamente, no mediante indicadores de rol en el portal público | Configuración del despliegue |
| **Procedencia de entrada = de salida** | AGPL-3.0; DCO (`Signed-off-by` por commit), sin CLA | Licencia; flujo de trabajo de DCO (véanse las suplencias: aplicación suspendida como medida provisional nombrada) |

## Suplencias y cuestiones residuales abiertas

- **Superficies de miembros transitorias.** El agente de nodo, el portal de miembros, la tabla `participants` y el instalador son capacidades propiedad del frontend alojadas aquí desde la era de doble rol, a la espera de su migración. Están etiquetadas, se mantienen en funcionamiento y nunca se describen como el rol a largo plazo del coordinador.
- **La federación de coordinadores es un objetivo de diseño, no está construida.** Los checkpoints atestiguados (el modelo de transparencia de certificados reservado en la capa de registro y el stub `anchor/` del protocolo) son el objetivo nombrado para la no equivocación entre coordinadores. Hasta entonces, este es un despliegue de un solo coordinador: el problema abierto 7 de la arquitectura — el cómputo soberano compra una salida mecánica, no económica — se aplica plenamente y está nombrado, no resuelto.
- **Autenticación de frontend-como-operador — BUILT sobre el canal de coordinación.** La superficie `/v0` del lado de los nodos y la inscripción de claves públicas de nodos aceptan ahora una transmisión de operador 2-de-7 (conjunto rotativo de siete claves, encabezado `X-SohoCloud-Operator`, ventana de repetición por `(operator,coordinator)`) mediante un selector de operador-o-SPIFFE: el encabezado selecciona la ruta del operador; su ausencia mantiene la ruta SPIFFE existente para los nodos directos/satélite. La autenticidad de los nodos en ambas rutas proviene de la propia firma ed25519 de cada mensaje (verificada contra `node_protocol_keys`), por lo que la ruta de retransmisión por operador no añade ningún SVID por nodo. En la ruta del operador, el adaptador vincula cada mensaje al operador que registró el nodo (`nodes.operator_id`, migración 030): un operador solo puede hablar por sus propios nodos, nunca por los de otro operador y nunca por los de un participante. Verificación: pruebas unitarias de `OperatorAuth`/`OperatorOrSPIFFE`; Suite B del arnés de conformidad; `TestAdapter_Bind_OperatorPath`; `TestV0_OperatorPath_EndToEnd` (listado, latido y sondeo de trabajos retransmitidos en el canal; la credencial de otro operador, rechazada). Cuestión residual: ningún operador ha completado todavía la inscripción de extremo a extremo (bloqueada por el transporte de correo de 2FA), por lo que la ruta está verificada en pruebas, aún no en producción.
- **Contraparte de la liquidación en dinero fiat.** Para los nodos registrados por un operador, esto lo responde la decisión 0002 de Cloudy: el coordinador liquida solo con el frontend, solo por una tarifa de transporte, y no paga a ningún miembro — un nodo propiedad de un operador nunca llega al liberador de pagos de Stripe (`EligiblePayouts` hace la unión a través de `participants`; verificación `TestEligiblePayouts_SkipsOperatorNodes`). La tarifa de transporte en sí aún no está construida. Los nodos propiedad de participantes conservan el pago transitorio de Stripe hasta que migren; en cualquier caso, la liquidación permanece del lado del fiat, nunca confundida con el crédito de los miembros.
- **Los nodos registrados por un operador reciben trabajos solo de su operador (tramo 2).** Un operador coloca un trabajo en uno de sus propios nodos con `POST /operators/jobs` (solo credencial de operador; la migración 031 registra `jobs.operator_id`, y un trabajo tiene exactamente un remitente). El comprador eligió al productor, y con ello el nodo, en el frontend del operador, donde viven los precios (decisiones 0002 y 0003 de Cloudy): la ruta no acepta ni comprador ni precio, el coordinador no hace emparejamiento ni fijación de precios para ese trabajo, no hace ninguna consulta a Stripe y no escribe ninguna fila de medición cuando este se completa. La imagen se verifica contra la lista de permitidos y el nodo contra las mismas verificaciones de colocación que usa el emparejador; la propiedad se verifica primero, con una misma respuesta para un nodo desconocido y para el nodo de otro propietario. Un trabajo de operador nunca sale del nodo del operador: el recolector de trabajos obsoletos lo deja programado cuando el nodo queda fuera de línea (el nodo puede volver), y un trabajo de operador declinado falla para que el frontend pueda elegir de nuevo, en lugar de que, en cualquiera de los dos casos, se reasigne al nodo de un participante. El operador puede elegir el id del trabajo (`job_id` opcional, un UUID canónico en minúsculas) para que una solicitud repetida tras una respuesta perdida sea segura: el mismo id con el mismo operador, el mismo nodo y la misma tarea devuelve el trabajo ya colocado (200, nada nuevo escrito, sea cual sea su estado), el mismo id con una tarea distinta o un id que usa otro trabajo se rechaza (409), y las repeticiones concurrentes colocan exactamente un trabajo. El emparejador compartido (`matchLocked`, detrás de `FindMatch` y de la verificación previa de trabajos) sigue omitiendo los nodos registrados por un operador, de modo que los trabajos del mercado de participantes nunca caen en ellos. **Suplencias:** solo cargas de trabajo de cómputo (la impresión necesita el ciclo de vida de confirmación del contribuidor, el almacenamiento funciona con arrendamientos); cada asignación lleva todavía el antiguo reparto de tarifas contribuidor/plataforma hasta que cambien los términos de tarifas del protocolo (decisión 0002). Verificación: `TestOperatorJob_EndToEnd` (listado, colocación, sondeo e informe firmado en el canal; se rechazan otro operador, el nodo de un participante y un trabajo sobredimensionado, de tamaño cero o de impresión; una misma respuesta para los nodos desconocidos y los ajenos), `TestOperatorJob_NodeOffline_StaysOnOperatorNode`, `TestOperatorJob_NodeDeclines_FailsInPlace`, `TestOperatorJob_ChosenJobID_Repeatable`, `TestOperatorJob_ChosenJobID_ConcurrentRepeats`, `TestCreateOperatorJob_OwnNodeOnly`, `TestCreateOperatorJob_SameIDOnce`, `TestCompleteJob_OperatorJobIsNotMetered`, `TestSubmitOperatorJob_*`, `TestNodeRegistry_FindMatch_SkipsOperatorNodes`.
- **La aplicación del DCO está suspendida como medida provisional nombrada (2026-07-12).** El flujo de trabajo `dco.yml` está deshabilitado — no eliminado — para el impulso de establecimiento de la pila, por decisión del custodio. Según el estándar de procedencia de la arquitectura: el pacto en sí nunca se suspende (las contribuciones siguen entrando en el común AGPL con entrada = salida, el Contributor Covenant no se ve afectado); la reinstauración está comprometida y es una sola acción (`gh workflow enable DCO`); y la brecha es honesta — los commits hechos durante la ventana no pueden certificarse retroactivamente, por lo que la ventana se mantiene corta y su inicio y su fin constan en el registro. Los commits creados por agentes siguen llevando `Signed-off-by` durante toda la ventana, en cualquier caso.

## Declaración de dependencias

Consume `sohocloud-protocol` en una etiqueta de versión publicada — la dependencia hoja que comparten tanto este coordinador como los frontends. No depende de ningún frontend ni de ningún código de la economía de miembros; la economía de miembros vive por encima de esta capa y no debe migrar hacia abajo dentro de ella.

## Notas específicas del producto (al final, según la regla de orden)

Despliegue de referencia en soholink.org; dominio de confianza `spiffe://soholink.org`. Cloudy es el frontend de referencia. Ninguno de los dos es privilegiado por el protocolo.

El mercado transitorio de miembros enlaza a **Check my job** en
`/consumer/job/check`. El alojamiento de aplicaciones, el cómputo por lotes y la inferencia
de IA pueden verificarse contra la lista de permitidos de imágenes vigente y el hardware
registrado. Las verificaciones de país, CPU, RAM, GPU, disco, exclusión por propiedad y
exclusión voluntaria de recursos son las mismas que usa el despacho. Cada nodo excluido se
cuenta en su primera verificación fallida, de modo que el recuento de una razón no es un
censo aparte de todos los nodos que incumplen esa condición. Los nodos propios, los nodos
excluidos explícitamente y los nodos registrados por un operador (que aún no reciben
trabajos; véanse las suplencias) se omiten por completo.

La verificación previa solo lee el estado local del coordinador: no programa, no reserva,
no crea trabajos, no genera tokens de trabajo, no toca los pagos ni registra la demanda
enviada. `TestJobPreflightIsReadOnlyAndRechecksAvailability` la ejercita sin base de datos,
sin secreto de tokens y sin programador. La confirmación usa `SubmitJob` de nuevo, de modo
que una vista previa no puede eludir una exclusión voluntaria o un cambio de imagen
posteriores. Todas las rutas nuevas del portal requieren la sesión de miembro existente.
El coordinador aloja el catálogo de descripciones de impedimentos, que únicamente el
portal transitorio del frontend muestra. Estas frases son texto de presentación, nunca
campos del protocolo compartido. No se añaden al protocolo compartido campos de persona ni
mensajes de vista previa.

**Límites:** las vistas previas que no pueden colocarse no se cuentan como rechazos en el
sondeo de demanda.
La ruta de envío existente usa `SLAStandard` (un nodo).
El estado de preparación informa de la elegibilidad anunciada, no de una reserva de
recursos libres ni del éxito en tiempo de ejecución. Los latidos y la sincronización de las
exclusiones voluntarias pueden retrasarse; las compuertas locales del agente siguen siendo
la autoridad. Las reglas de precios, crédito, reputación y gobernanza no cambian. Estas
pruebas de comportamiento no son nuevos vínculos del registro de Janus y no certifican la
conformidad de toda la pila.

### Ejemplos de Check my job

La verificación de disponibilidad muestra la imagen verificada y los requisitos de recursos
antes de la confirmación. La confirmación envía esa instantánea verificada, aunque el
formulario editable de verificación haya cambiado desde entonces. SubmitJob valida de nuevo
la disponibilidad actual. Tras un error de envío, revisa el panel antes de volver a
intentarlo; un error puede dejar el resultado desconocido. Las solicitudes de verificación
previa se detienen cuando se cancela la solicitud del portal. La telemetría de demanda de
disco se satura en el valor máximo en MB de un entero con signo de 64 bits, en lugar de
desbordarse, para entradas de disco aceptadas inusualmente grandes.

Estos ejemplos locales usan nodos de muestra; ningún worker ejecutó el trabajo.

![Verificación de disponibilidad de un trabajo de cómputo](docs/screenshots/compute-preflight.png)

![Trabajo programado tras la confirmación](docs/screenshots/compute-job-submitted.png)
