#!/bin/bash

# Script para ejecutar tests con cobertura excluyendo patrones de .covignore
# Uso: ./scripts/test-coverage.sh [html|total|simple]

set -e

# Colores para output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Archivos de salida
COVERAGE_FILE="coverage.out"
COVERAGE_HTML="coverage.html"

# Leer patrones de .covignore si existe
EXCLUDE_PATTERN=""
if [ -f ".covignore" ]; then
    echo -e "${BLUE}Leyendo .covignore...${NC}"
    
    # Construir expresión regular desde .covignore
    while IFS= read -r line || [ -n "$line" ]; do
        # Ignorar líneas vacías y comentarios
        if [[ ! -z "$line" && ! "$line" =~ ^# ]]; then
            # Limpiar espacios en blanco
            line=$(echo "$line" | xargs)
            
            if [ -z "$EXCLUDE_PATTERN" ]; then
                EXCLUDE_PATTERN="$line"
            else
                EXCLUDE_PATTERN="$EXCLUDE_PATTERN|$line"
            fi
        fi
    done < .covignore
    
    echo -e "${BLUE}Excluyendo: $EXCLUDE_PATTERN${NC}"
fi

# Obtener lista de paquetes
if [ -z "$EXCLUDE_PATTERN" ]; then
    PACKAGES=$(go list ./...)
else
    # Excluir el paquete main (raíz del proyecto) si main.go está en .covignore
    if [[ "$EXCLUDE_PATTERN" == *"main.go"* ]]; then
        PACKAGES=$(go list ./... | grep -v -E "$EXCLUDE_PATTERN|^github.com/z-repos/template-api-go$")
    else
        PACKAGES=$(go list ./... | grep -v -E "$EXCLUDE_PATTERN")
    fi
fi

# Ejecutar según el argumento
case "${1:-simple}" in
    html)
        echo -e "${GREEN}Generando reporte HTML de cobertura...${NC}"
        go test $PACKAGES -coverprofile=$COVERAGE_FILE
        go tool cover -html=$COVERAGE_FILE -o $COVERAGE_HTML
        echo -e "${GREEN}✓ Reporte generado: $COVERAGE_HTML${NC}"
        
        # Mostrar también el total
        echo ""
        go tool cover -func=$COVERAGE_FILE | grep total
        
        # Abrir en navegador (solo en macOS)
        if [[ "$OSTYPE" == "darwin"* ]]; then
            open $COVERAGE_HTML
        fi
        ;;
    
    total)
        echo -e "${GREEN}Calculando cobertura total...${NC}"
        go test $PACKAGES -coverprofile=$COVERAGE_FILE
        echo ""
        go tool cover -func=$COVERAGE_FILE | grep total
        ;;
    
    simple|*)
        echo -e "${GREEN}Ejecutando tests con cobertura...${NC}"
        go test $PACKAGES -cover
        ;;
esac

