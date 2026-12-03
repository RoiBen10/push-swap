# push-swap

Trier une liste de nombres avec deux piles et 11 instructions en Go

- `push-swap` affiche les instructions qui trient la liste
- `checker` lit des instructions et dit OK ou KO

## Lancer

```console
make
./push-swap "2 1 3 6 5 8"
ARG="4 67 3 87 23"; ./push-swap "$ARG" | ./checker "$ARG"
make test
```

Sans make

```console
go build -o push-swap ./cmd/push-swap
go build -o checker ./cmd/checker
```

## Le code

```
cmd/             les deux main
internal/parser  lecture des arguments et des instructions
internal/stack   les piles et les 11 instructions
internal/sorter  le tri
internal/checker verifie le resultat
internal/display Error OK KO et les instructions
```

## Le tri

- 7 nombres ou moins on teste tout avec un bfs donc on a le minimum
- au dessus on vide a dans b puis on remet a chaque fois le nombre le moins cher a placer

Environ 570 coups pour 100 nombres et 4500 pour 500
