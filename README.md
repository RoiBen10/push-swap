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
cmd/push-swap/      le main de push-swap
cmd/checker/        le main de checker
pushswap/parse.go   lecture des arguments
pushswap/stack.go   les piles et les 11 instructions
pushswap/sort.go    le tri
```

## Le tri

- 3 nombres on met le plus grand en bas puis sa si besoin
- 6 nombres ou moins on pousse les plus petits dans b pour garder 3 nombres dans a puis on ramene tout
- au dessus on vide a dans b puis on remet a chaque fois le nombre le moins cher a placer

Environ 7 coups pour 5 nombres 575 pour 100 et 4600 pour 500
