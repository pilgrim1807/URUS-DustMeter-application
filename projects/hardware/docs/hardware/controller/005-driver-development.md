# Разработка драйверов устройств для Ecomon.Controller

## Структура драйвера

### Общие требования к драйверу

Для Ecomon.Controller драйверы пишутся на языке Go и общее требование к драйверу
заключается в соответствии интерфейсу:

```golang
type Sensor interface {
    Read(context.Context) ([]Reading, error)
}
```

Драйверы могут принимать в себя произвольную по структуре конфигурацию, для этого
предусмотрен механизм передачи параметра `options` из общей JSON-конфигурации
конструктору драйвера в виде `json.RawMessage`.

Для инициализации устройств (а так же сущностей типа `locator` и `sender`) используются
registry имплементаций, позволяющие производить авторегистрацию конкретной имплементации
под строковым наименованием - именем драйвера.

Для этого необходимо реализовать метод `init` в коде драйвера и вызывать в нем функцию
`sensors.Register`:

<!-- markdownlint-disable line-length -->
```golang
import (
    "urus.city/projects/hardware/sensors"
)

func init() {
    sensors.Register("driverName", func(opts json.RawMessage) (sensors.Sensor, error) {
        cfg, err := NewConfigFromJSON(opts)
        if err != nil {
            return nil, err
        }

        return New(cfg)
    })
}
```
<!-- markdownlint-enable line-length -->

В указанном примере функция `NewConfigFromJSON` является конструктором структуры
`Config`, принимающей JSON-представление. `New` - конструктор самого драйвера.

Чтобы драйвер был скомпилирован вместе с исполняемым файлом, использующего его приложения,
нужно импортировать в инициализатор: `projects/hardware/initializers/sensors.go`
по аналогии с другими драйверами:

```golang
import (
    // Register linux/cpu sensor
    _ "urus.city/projects/hardware/sensors/linux/cpu"

    // Register linux/disk sensor
    _ "urus.city/projects/hardware/sensors/linux/disk"

    // Register linux/memory sensor
    _ "urus.city/projects/hardware/sensors/linux/memory"

    // Register raspberrypi4/cpu_temperature sensor
    _ "urus.city/projects/hardware/sensors/raspberrypi4/cpu_temperature"

    // Register wirenboard6/power sensor
    _ "urus.city/projects/hardware/sensors/wirenboard6/power"
)
```

После чего драйвер станет доступен по имени из общей JSON-конфигурации и ему автоматически
будут переданы параметры из JSON-поля `options` соответствующего определения драйвера,
при их наличии.

После импортирования package'а в `initializers` необходимо обновить соответствующий
тест для сенсоров, локаторов или сендеров:

- locators: `projects/hardware/initializers/locators_test.go`
- senders: `projects/hardware/initializers/senders_test.go`
- sensors: `projects/hardware/initializers/sensors.go`

В каждом из вышеперечисленных файлов находится перечень сущностей, ожидаемых быть
зарегистрированными в соответствующем registry. Этот тест должен не проходить при
любом из следующих состояний:

- зарегистрирован не ожидаемый драйвер соответствующего типа
- драйвер ожидает быть зарегистрированным, но не в registry отсутствует

запустить отдельно этот набор тестов можно следующим образом:

```shell
bazel test //projects/hardware/initializers/...
```

### Ручная проверка корректности добавления драйвера в скомпилированном приложении

Для обращения к драйверам устройств напрямую есть специальная утилита `sampler`
(`projects/hardware/cmd/tools/sampler`), позволяющая выполнить произвольное
количество чтений через произвольный драйвер с использованием кастомной конфигурации.

Данный инструмент использует ровно такой же механизм инициализации драйверов сенсоров,
что и Ecomon.Controller, таким образом работа и доступность драйвера устройства в
`sampler` автоматически означает корректность регистрации драйвера.

### Общие требования к коду, работающему в долгоживущих приложениях

- Для всей бизнес-логики внутри драйверов устройств должны быть написаны тесты
- Во всех случаях возникновения ошибок драйвер должен возвращать объект типа `error`
  избегая вызовов `panic()` явным и/или неявным методом
- Стоит избегать накопления открытых сокетов, буферов памяти, т.к. инстанс драйвера
  инициализируется лишь однажды при инициализации приложения
- При необходимости логирования поведения драйвера стоит использовать библиотеку
  `https://github.com/sirupsen/logrus`, избегать использования уровня `Error` в
  пользу возвращения ошибки из метода `Read()`, использование уровня `Fatal` запрещено.
