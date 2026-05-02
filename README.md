# 🌐 Linguanski Functions

**Funciones serverless desplegadas en [DigitalOcean Functions](https://www.digitalocean.com/products/functions)** para servir datos de países e idiomas.

---

## 📋 Tabla de Contenidos

- [Descripción](#-descripción)
- [Arquitectura](#-arquitectura)
- [Requisitos](#-requisitos)
- [Configuración Inicial](#-configuración-inicial)
- [Estructura del Proyecto](#-estructura-del-proyecto)
- [Funciones Disponibles](#-funciones-disponibles)
  - [countries/lists](#countrieslists)
  - [languages/lists](#languageslists)
- [Despliegue](#-despliegue)
- [Uso de las Funciones](#-uso-de-las-funciones)
- [Variables de Entorno](#-variables-de-entorno)
- [Tecnologías](#-tecnologías)
- [Licencia](#-licencia)

---

## 📖 Descripción

Linguanski Functions es un conjunto de **funciones serverless** escritas en **Go** que se ejecutan en la plataforma **DigitalOcean Functions** (basada en Apache OpenWhisk). Su propósito es exponer endpoints HTTP públicos para consultar información de países e idiomas desde una base de datos PostgreSQL.

---

## 🏗️ Arquitectura

```
┌─────────────────────────────────────────────────────────────┐
│                    DigitalOcean Functions                    │
│                                                             │
│  ┌────────────────────┐    ┌──────────────────────────────┐ │
│  │  countries/lists   │    │     languages/lists          │ │
│  │  (Go 1.20)         │    │     (Go 1.20)                │ │
│  │  - Lista países    │    │     - Saludo personalizado   │ │
│  │  - Conexión a PG   │    │                              │ │
│  └────────┬───────────┘    └──────────────────────────────┘ │
│           │                                                 │
│           ▼                                                 │
│  ┌────────────────┐                                         │
│  │  PostgreSQL DB │                                         │
│  └────────────────┘                                         │
└─────────────────────────────────────────────────────────────┘
```

---

## ✅ Requisitos

- [DigitalOcean](https://cloud.digitalocean.com) cuenta activa
- [Doctl](https://docs.digitalocean.com/reference/doctl/) CLI configurado con tu cuenta
- [Go](https://go.dev/dl/) 1.20 o superior (para desarrollo local)
- Acceso a una base de datos **PostgreSQL**

---

## ⚙️ Configuración Inicial

### 1️⃣ Instalar Doctl

```bash
# macOS (Homebrew)
brew install doctl

# Linux (snap)
snap install doctl

# Verificar instalación
doctl version
```

### 2️⃣ Autenticar Doctl

```bash
doctl auth init
# Te pedirá tu token de acceso de DigitalOcean
```

### 3️⃣ Instalar el plugin de serverless

```bash
doctl serverless install
```

### 4️⃣ Conectar con el namespace de Functions

```bash
doctl serverless connect
```

---

## 📁 Estructura del Proyecto

```
linguanski-fn/
├── apis/
│   ├── .gitignore
│   ├── project.yml              # 📝 Configuración del proyecto serverless
│   └── packages/
│       ├── countries/
│       │   └── lists/
│       │       ├── go.mod        # 🎯 Dependencias Go
│       │       └── list.go       # 📄 Función countries/lists
│       ├── languages/
│       │   └── lists/
│       │       ├── go.mod        # 🎯 Dependencias Go
│       │       └── list_languages.go  # 📄 Función languages/lists
│       └── shared/
│           └── my_utils.go       # 🔧 Utilidades compartidas
├── l.http                        # 📡 Ejemplos de peticiones HTTP
└── README.md                     # 📘 Este archivo
```

---

## 🚀 Funciones Disponibles

### countries/lists

Obtiene una lista de todos los países desde la base de datos PostgreSQL.

- **Runtime:** Go 1.20
- **Entrypoint:** `Main`
- **Web:** ✅ Sí (`web: true`)
- **Token de seguridad:** `xunsecuretoken`

#### 📥 Respuesta

```json
{
  "body": [
    {
      "id": 1,
      "name": "Chile",
      "flag": "🇨🇱"
    },
    {
      "id": 2,
      "name": "México",
      "flag": "🇲🇽"
    }
  ]
}
```

---

### languages/lists

Función de ejemplo que retorna un saludo personalizado.

- **Runtime:** Go 1.20
- **Entrypoint:** `CustomMain`
- **Web:** ✅ Sí (`web: true`)
- **Token de seguridad:** `xunsecuretoken`

#### 📥 Parámetros

| Parámetro | Tipo   | Opcional | Descripción                    |
|-----------|--------|----------|--------------------------------|
| `name`    | string | ✅       | Nombre para personalizar el saludo |

#### 📤 Respuesta

```json
{
  "body": "Hello languages!"
}
```

---

## 🚢 Despliegue

### Desplegar todo el proyecto

```bash
cd apis
doctl serverless deploy .
```

### Desplegar un paquete específico

```bash
doctl serverless deploy . --package countries
```

### Ver funciones desplegadas

```bash
doctl serverless list functions
```

### Ver logs de una función

```bash
doctl serverless activations logs --function countries/lists
```

---

## 📡 Uso de las Funciones

Una vez desplegadas, puedes invocar las funciones mediante HTTP.

### 🌍 countries/lists

```bash
curl -X GET "https://faas-sfo3-7872a1dd.doserverless.co/api/v1/web/fn-bc85ab79-5299-468e-bb30-3c77802f60a0/countries/lists" \
  -H "Content-Type: application/json" \
  -H "X-Require-Whisk-Auth: xunsecuretoken"
```

### 🗣️ languages/lists

```bash
curl -X GET "https://faas-sfo3-7872a1dd.doserverless.co/api/v1/web/fn-bc85ab79-5299-468e-bb30-3c77802f60a0/languages/lists" \
  -H "Content-Type: application/json" \
  -H "X-Require-Whisk-Auth: xunsecuretoken"

# Con parámetro personalizado
curl -X POST "https://faas-sfo3-7872a1dd.doserverless.co/api/v1/web/fn-bc85ab79-5299-468e-bb30-3c77802f60a0/languages/lists" \
  -H "Content-Type: application/json" \
  -H "X-Require-Whisk-Auth: xunsecuretoken" \
  -d '{"name": "mundo"}'
```

> ⚠️ **Nota:** Reemplaza la URL base con la de tu propio namespace después del despliegue.

---

## 🔐 Variables de Entorno

| Variable         | Descripción                          | ¿Requerida? |
|------------------|--------------------------------------|-------------|
| `DATABASE_URL`   | Cadena de conexión a PostgreSQL      | ✅ Sí       |

Ejemplo de `DATABASE_URL`:

```
postgres://postgres:pass@localhost:5432/db
```

---

## 🛠️ Tecnologías

| Tecnología               | Versión   | Propósito                        |
|--------------------------|-----------|----------------------------------|
| [Go](https://go.dev/)    | 1.20      | Lenguaje de programación         |
| [GORM](https://gorm.io/) | v1.25.12  | ORM para PostgreSQL              |
| [Logrus](https://github.com/sirupsen/logrus) | v1.9.3 | Logger estructurado              |
| [DigitalOcean Functions](https://www.digitalocean.com/products/functions) | — | Plataforma serverless (Apache OpenWhisk) |

---

## 📄 Licencia

Este proyecto es de uso privado/educativo.

