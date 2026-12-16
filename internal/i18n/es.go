package i18n

// spanish holds the Spanish translations. Keys missing here fall back to
// the English catalog at SetLanguage time.
var spanish = Catalog{
	"app.header":  "GoForge %s\nBase de datos: %s\nMigraciones: %s\n\n",
	"app.version": "GoForge %s\n",
	"app.error":   "Error: %v\n",

	"init.created":        "Se creó %s y ./migrations\n",
	"init.created_full":   "Se crearon %s, ./migrations y %s\n",
	"init.driver_line":    "Driver: %s\n",
	"init.edit_env":       "Edita %s y reemplaza los placeholders CHANGE_* con tus valores reales:\n  DATABASE_URL=%s\n",
	"init.env_untouched":  "%s ya existe, se dejó intacto.\n",
	"init.already_exists": "%s ya existe",

	"make.created_go":  "Se creó %s\nEjecuta `goforge generate` para registrarla.\n",
	"make.created_sql": "Se creó %s\nSe creó %s\n",
	"generate.created": "Se generó %s\n",
	"validate.ok":      "Las migraciones son válidas.",

	"migrate.nothing":       "No hay nada que migrar.",
	"migrate.applied_one":   "\n%d migración aplicada correctamente.\n",
	"migrate.applied_other": "\n%d migraciones aplicadas correctamente.\n",

	"rollback.nothing":    "No hay nada que revertir.",
	"rollback.done_one":   "\n%d migración revertida correctamente.\n",
	"rollback.done_other": "\n%d migraciones revertidas correctamente.\n",

	"reset.nothing":    "No hay nada que restablecer.",
	"reset.done_one":   "\n%d migración restablecida correctamente.\n",
	"reset.done_other": "\n%d migraciones restablecidas correctamente.\n",

	"fresh.confirm":             "migrate:fresh revierte y vuelve a aplicar todas las migraciones; vuelve a ejecutar con --yes para confirmar",
	"baseline.version_required": "migrate:baseline requiere --version N (la mayor versión de migración que ya existe en la base de datos)",
	"baseline.nothing":          "Nada que adoptar: el historial ya coincide.",
	"baseline.done":             "\n%d migración(es) adoptada(s), %d checksum(s) reparado(s). No se ejecutó ninguna migración.\n",
	"confirm.baseline.warning":  "[ADVERTENCIA] migrate:baseline marca como aplicadas todas las migraciones hasta la versión %d SIN ejecutarlas.\n",
	"reset.confirm":             "migrate:reset revierte todas las migraciones aplicadas; vuelve a ejecutar con --yes para confirmar",

	// Confirmaciones y prompts interactivos.
	"confirm.word":                  "si",
	"confirm.type_to_confirm":       "Escriba \"%s\" para confirmar: ",
	"confirm.cancelled":             "Operación cancelada por el usuario (la confirmación debe ser exactamente \"%s\").\n",
	"confirm.cancelled_step":        "Operación cancelada en el paso %d. No se realizaron cambios.\n",
	"confirm.non_tty_error":         "se requiere el flag --yes para ejecutar en entornos no interactivos",
	"confirm.migrate.header_one":    "Se aplicará la siguiente %d migración pendiente:\n",
	"confirm.migrate.header_other":  "Se aplicarán las siguientes %d migraciones pendientes:\n",
	"confirm.migrate.prompt":        "¿Está seguro de que desea aplicar estas migraciones?\n",
	"confirm.rollback.warning":      "[ADVERTENCIA] Operación destructiva: Esta acción revertirá cambios en la base de datos.\n",
	"confirm.rollback.header_one":   "Se revertirá la siguiente %d migración (Lote %d):\n",
	"confirm.rollback.header_other": "Se revertirán las siguientes %d migraciones (Lote %d):\n",
	"confirm.rollback.step1":        "[1/2] ¿Está seguro de que desea revertir esta migración?\n",
	"confirm.rollback.step2":        "[2/2] ESTA ACCIÓN NO SE PUEDE DESHACER. Escriba \"%s\" para confirmar definitivamente: ",
	"confirm.reset.warning":         "[PELIGRO] migrate:reset revertirá TODAS las migraciones aplicadas y eliminará datos.\n",
	"confirm.reset.step1":           "[1/2] ¿Está seguro de que desea revertir TODAS las migraciones?\n",
	"confirm.reset.step2":           "[2/2] TODOS LOS DATOS SERÁN ELIMINADOS. Escriba \"%s\" por segunda vez para ejecutar: ",
	"confirm.fresh.warning":         "[PELIGRO] migrate:fresh revertirá TODAS las tablas y datos antes de re-aplicar.\n",
	"confirm.fresh.step1":           "[1/2] ¿Está seguro de que desea reiniciar y volver a aplicar todas las migraciones?\n",
	"confirm.fresh.step2":           "[2/2] TODOS LOS DATOS SERÁN ELIMINADOS. Escriba \"%s\" por segunda vez para ejecutar: ",

	"status.empty":   "No se encontraron migraciones.",
	"status.applied": "✓ aplicada (lote %d)",
	"status.pending": "✗ pendiente",
	"status.dirty":   "[DIRTY]",

	"doctor.header":               "GoForge doctor",
	"doctor.all_passed":           "Todas las verificaciones pasaron.",
	"doctor.some_failed":          "Algunas verificaciones fallaron.",
	"doctor.checks_failed_one":    "%d verificación falló",
	"doctor.checks_failed_other":  "%d verificaciones fallaron",
	"doctor.check.config":         "Configuración",
	"doctor.check.env":            ".env",
	"doctor.check.migrations_dir": "Directorio de migraciones",
	"doctor.check.db_connection":  "Conexión a la base de datos",
	"doctor.check.history":        "Historial de migraciones",
	"doctor.check.locking":        "Bloqueo (lock)",
}
