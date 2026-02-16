#!/bin/bash

OLD_MODULE="github.com/z-repos/template-api-go"

echo "Ingresa el nuevo nombre del módulo (ej: github.com/tu-usuario/mi-nuevo-proyecto):"
read NEW_MODULE

if [ -z "$NEW_MODULE" ]; then
    echo "El nombre del módulo no puede estar vacío. Saliendo."
    exit 1
fi

echo "Cambiando el nombre del módulo en go.mod..."
go mod edit -module "$NEW_MODULE"

echo "Reemplazando las referencias de importación en los archivos Go..."
# Usar `grep -rl` para encontrar los archivos y `xargs sed` para el reemplazo
grep -rl "$OLD_MODULE" . | xargs sed -i '' -e "s|$OLD_MODULE|$NEW_MODULE|g"

echo "Ejecutando go mod tidy..."
go mod tidy

echo "Configuración completa. ¡Tu proyecto ya está listo!"