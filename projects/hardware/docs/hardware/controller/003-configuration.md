# Конфигурация

## Структура конфигурационно файла ecomon2-controller

По умолчанию, конфигурационный файл ecomon2-controller читается из корневой
файловой системы по заранее определенному пути: `/etc/ecomon2/controller.json`.
При необходимости, ecomon2-controller можно указать путь до конфигурационного файла
через параметр `-config`.

Пример конфигурационного файла:

```json
{
    "logging": {
        "level": "trace"
    },
    "runner": {
        "check_interval_ns": 120000000000,
        "sensor_polling_strategy": "sequential"
    },
    "sensors": [
        {
            "name": "cpu",
            "driver": "linux/cpu"
        },
        {
            "name": "memory",
            "driver": "linux/memory"
        },
        {
            "name": "h2s",
            "driver": "i2c",
            "options": {
                "tty": "/dev/ttyUSB0",
                "speed": 9600,
                "data_bits": 8
            }
        },
        {
            "name": "wind",
            "driver": "rs485",
            "options": {
                "tty": "/dev/ttyUSB1",
                "slave_id": 1,
                "speed": 38400,
                "data_bits": 8,
                "parity": 0,
                "stop_bits": 1,
                "timeout": 3000000000
            }
        }
    ],
    "locator": {
        "driver": "static",
        "options": {
            "latitude": 12.34,
            "longitude": 34.12
        }
    },
    "senders": [
        {
            "driver": "http",
            "name": "ecomon.cloud",
            "options": {
                "device_ext_id": "urustestdevice1",
                "endpoint": "https://http-ingest.urusit.dev/v1/store/<testdevicetoken>",
                "http_timeout_ns": 30000000000,
                "max_sensors_per_packet": 30,
                "method": "POST",
                "schema": "thingenix"
            }
        },
        {
            "driver": "http",
            "name": "mosreg",
            "options": {
                "device_ext_id": "urustestdevice1",
                "endpoint": "http://dest2.example.com",
                "http_timeout_ns": 10000000000,
                "method": "POST",
                "schema": "mosreg_v1_json",
                "sensor_whitelist": [
                    "cpu_uptime",
                    "gas1_COppm",
                    "gas1_H2Sppm",
                    "gas1_humidity",
                    "gas1_NH3ppm",
                    "gas1_NO2ppm",
                    "gas1_pressure",
                    "gas1_temperature"
                ]
            }
        }
    ]
}
```

Архитектурно ecomon2-controller состоит из нескольких компонентов:

- Runner - core-компонент, обеспечивающий планирование исполнения операций
- Sensor - драйвер устройства для его опроса
- Sender - драйвер интерфейса приема данных для их отправки
- Locator - драйвер источника местоположения

Как видно из файла конфигурации и описания компонентов выше - конфигурационный файл
позволяет настроить каждый из них, за исключением общей секции `logging`, которая
относится ко всему приложению в целом.

Базовые конвенции:

У каждого компонента могут быть свои собственные настройки, такие настройки описываются
в конкретном драйвере sensor'а/sender'а/locator'а и передаются при его инициализации
напрямую, в конфигурационном файле такие настройки обычно содержатся в поле `options`.
