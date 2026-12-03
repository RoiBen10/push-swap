# push-swap

Projet push-swap en Go avec deux programmes

- `push-swap` donne les instructions pour trier les nombres
- `checker` lit des instructions et dit OK ou KO

## Compiler

```console
make
```

ou sans make

```console
go build -o push-swap ./cmd/push-swap
go build -o checker ./cmd/checker
```

## Utiliser

```console
$ ./push-swap "2 1 3 6 5 8"
pb
pb
ra
sa
rrr
pa
pa
$ ARG="4 67 3 87 23"; ./push-swap "$ARG" | ./checker "$ARG"
OK
```

## Tests

```console
make test
```

## Organisation

```
cmd/push-swap    le main de push-swap
cmd/checker      le main de checker
internal/parser  lecture des arguments et des instructions
internal/stack   les deux piles et les 11 instructions
internal/sorter  algo de tri
internal/checker execute les instructions et verifie le resultat
internal/display affichage de Error OK KO et des instructions
```

## Algo

- 7 nombres ou moins on teste toutes les possibilites avec un parcours en largeur donc on a toujours le minimum
- au dessus on envoie tout dans b sauf 3 puis on remet chaque nombre dans a en prenant a chaque fois celui qui coute le moins de coups

En moyenne ca fait environ 570 coups pour 100 nombres et 4500 pour 500 nombres
