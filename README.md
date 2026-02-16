# Template API Go

Este proyecto es un template para crear aplicaciones API en Go siguiendo las mejores prácticas de arquitectura y organización de código.

## Descripción

Este template proporciona una estructura base para desarrollar APIs REST en Go con las siguientes características:

- **Arquitectura limpia**: Separación clara entre handlers, servicios, repositorios y dominios
- **Estructura modular**: Organización del código en capas bien definidas
- **Dependency Injection**: Sistema de inyección de dependencias para facilitar testing
- **Configuración flexible**: Manejo de configuración mediante variables de entorno
- **Logging estructurado**: Sistema de logging integrado
- **Mocks incluidos**: Mocks predefinidos para facilitar las pruebas unitarias

## Estructura del Proyecto

```
├── cmd/
│   └── api/           # Punto de entrada de la aplicación
├── dependencies/      # Configuración de dependencias
├── internal/
│   ├── domains/       # Modelos de dominio
│   ├── handlers/      # Controladores HTTP
│   ├── repositories/  # Capa de acceso a datos
│   ├── services/      # Lógica de negocio
│   ├── mocks/         # Mocks para testing
│   └── utils/         # Utilidades comunes
├── main.go           # Archivo principal
└── setup.sh          # Script de configuración inicial
```

## Instalación y Configuración

### Prerrequisitos

- Go 1.19 o superior
- Git

### Pasos de Instalación

1. **Clona el repositorio**:
   ```bash
   git clone <url-del-repositorio>
   cd template-api-go
   ```

2. **Ejecuta el script de configuración**:
   ```bash
   chmod +x setup.sh
   ./setup.sh
   ```

   ⚠️ **Importante**: Debes ejecutar el archivo `setup.sh` para realizar la migración de los paquetes y configurar el entorno de desarrollo correctamente.

3. **Instala las dependencias**:
   ```bash
   go mod tidy
   ```

4. **Ejecuta la aplicación**:
   ```bash
   go run main.go
   ```

## Uso del Template

Una vez configurado, puedes usar este template como base para tus proyectos:

1. **Personaliza los dominios**: Modifica los modelos en `internal/domains/`
2. **Implementa los repositorios**: Completa la lógica de acceso a datos en `internal/repositories/`
3. **Desarrolla los servicios**: Implementa la lógica de negocio en `internal/services/`
4. **Crea los handlers**: Define los endpoints en `internal/handlers/`
5. **Configura las rutas**: Actualiza las rutas en `cmd/api/routes.go`

## Configuración

El proyecto utiliza variables de entorno para la configuración. Crea un archivo `.env` en la raíz del proyecto con las siguientes variables:

```env
PORT=8080
LOG_LEVEL=info
DB_HOST=localhost
DB_PORT=5432
DB_NAME=your_database
DB_USER=your_user
DB_PASSWORD=your_password
```

## Testing

Para ejecutar las pruebas:

```bash
go test ./...
```

Para ejecutar las pruebas con cobertura:

```bash
go test -cover ./...
```

## Contribución

1. Fork el proyecto
2. Crea una rama para tu feature (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push a la rama (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

## Licencia

Este proyecto está bajo la Licencia MIT. Ver el archivo `LICENSE` para más detalles.

## Soporte

Si tienes preguntas o necesitas ayuda, por favor abre un issue en el repositorio.
