# Настройка устройств в качестве Экомон.Controller

## Disclaimer

В настоящий момент механизм в стадии Альфа-версии для устройств WirenBoard,
Raspberry PI 3 и Raspberry PI 4.

## Настройка нового устройства

### Конфигурация SSH-клиента

Добавление нового устройства - процесс происходящий на отдельной виртуальной машине,
выступающей в качестве шлюза для SSH-соединений и каждом устройстве в отдельности.
Перед началом процедуры настройки необходимо настроить локальный SSH-клиент:

~/.ssh/config:

```config
Host ssh-gateway.svc.hw.urusit.com
    User <username>
    ForwardAgent yes
```

`<username>` нужно заменить на свое имя пользователя. После добавления указанной
конфигурации SSH-client всегда по умолчанию будет использовать пользователя
`<username>` при подключении к хосту ssh-gateway.svc.hw.urusit.com и всегда
с использованием SSH-агента.

### WirenBoard

На устройствах WirenBoard имеется предустановленная версия ОС на базе Debian 9,
в связи с чем дополнительных действий на этом этапе не требуется.

### Raspberry PI 3, 4

На устройства семейства Raspberry PI предварительно нужно установить последнюю
версию Raspbian c [официального сайта](https://www.raspberrypi.org/software/).

### Установка ПО Ecomon.Controller & конфигурация ОС

Конфигурация всех Linux-based устройств осуществляется через [Ansible](https://docs.ansible.com),
спецификации находят в monorepo:/projects/hardware/specs/hardware/wirenboard

NOTE: для скачивания бинарных файлов ecomon2-controller необходим установленный
и настроенный GCloud CLI. Инструкции по установке и настройке:

- <https://cloud.google.com/sdk/docs/install>
- <https://cloud.google.com/sdk/gcloud/reference/auth/login>

```shell
ansible-playbook \
    --inventory=projects/hardware/specs/hardware/wirenboard/inventory.ini \
    projects/hardware/specs/hardware/wirenboard/site.yaml
```

Файл inventory: `monorepo:/projects/hardware/specs/hardware/wirenboard/inventory.ini`
Файл entrypoint для конфигурации всего: `projects/hardware/specs/hardware/wirenboard/site.yaml`

Конфигурация покрывает ssh-gateway'и и сами контроллеры.

Сама процедура настройки выглядит следующим образом:

- Подключить конфигурируемые устройства в сетевой свитч
- Подключить в тот же свитч устройство с которого осуществляется конфигурация
- Добавить в inventory файл новые устройства
- Запустить `ansible-playbook` как показано выше

#### Референс параметров устройств Ecomon.Controller

<!-- markdownlint-disable line-length -->
```ini
${hostname} ansible_host=${ansible_host} num_id=${num_id} ssh_listen_address=${ssh_listen_address} ecomon2_controller_access_token=${authenticationToken}
```
<!-- markdownlint-enable line-length -->

- `${hostname}`: имя хоста, должно быть задано в формате `<deviceType>-<eth0MacAddress>`;
    `<deviceType>` wb для WirenBoard, rpi для Raspberry PI; `<eth0MacAddress>`
    мак-адрес нулевого сетевого интерфейса без двоеточий
- `${ansible_host}`: ip address устройства на интерфейсе подключенном к свитчу
- `${num_id}`: уникальный числовой идентификатор устройства, используется для
    выделения порта для reverse-ssh и должен быть в диапазоне 32-64; таким образом
    максимум с reverse-ssh может быть всего не более 32-х устройств
- `${ecomon2_controller_access_token}`: токен аутентификации data channel'а
    http-receiver'а; для каждого устройства подразумевается использование
    уникального data-channel'а, устройства по device_id необходимо предварительно
    завести в ecomon с device_ext_id равным параметру `${hostname}`
