## Запуск

1. Скопируйте `.env.example` в `.env` и заполните значения
2. `docker-compose up --build`

## Детали реализации

1. > "Нельзя создать бронь на слот, временной интервал которого находится в прошлом"

понималось как "начало временного интервала в прошлом"

2. > "Просматривать список броней"

просматриваются в том числе и отмененные: и в `bookings/my`, и в `bookings/list`

[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/xR-tWBKa)
