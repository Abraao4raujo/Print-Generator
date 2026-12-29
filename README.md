# print (imprime)

Gera folhas para imprimir direto do terminal: números para sorteio, nomes aleatórios, letras, uma lista sua ou um bingo completo.

```
print a4 0-100
print a3 names 40
print a4 bingo
```

Mostra o PDF, você aperta **Enter** e vai para a impressora. Com `-y` imprime direto sem perguntar.

Um executável só, sem instalar nada, sem internet, sem dependências (só a biblioteca padrão do Go).

O programa se chama `imprime`; `print` é um atalho criado na instalação, porque Windows e Mac já têm um `print` próprio.

## Exemplos

Folhas geradas pelos próprios comandos.

| `print a4 1-100` | `print a4 names 40` |
|---|---|
| ![Folha com os números de 1 a 100 para recortar](exemplos/numeros.jpg) | ![Folha com 40 nomes aleatórios para recortar](exemplos/nomes.jpg) |

| `print a4 animals` | `print a4 1-100 -theme natal` |
|---|---|
| ![Folha com 24 animais ilustrados e seus nomes](exemplos/animais.jpg) | ![Números de 1 a 100 sobre a estampa de Natal](exemplos/numeros-natal.jpg) |

No bingo, as cartelas vêm primeiro e a última folha traz o que recortar para o sorteio:

**`print a4 bingo`**

![Quatro cartelas de bingo e a folha de números para sortear](exemplos/bingo.jpg)

**`print a4 bingo animals`**

![Cartelas de bingo com animais e a folha de animais para sortear](exemplos/bingo-animais.jpg)

**`print a4 bingo -theme natal`**

![Cartelas de bingo e números com a estampa de Natal](exemplos/bingo-natal.jpg)

**`print a4 bingo animals -theme anonovo`**

![Cartelas de bingo com animais e a estampa de Ano Novo](exemplos/bingo-animais-ano-novo.jpg)

## Comandos

| Comando | O que faz |
|---|---|
| `print a4 1-100` | números de 1 a 100 |
| `print a4 1-100 shuffle` | em ordem aleatória |
| `print a3 names 40` | 40 nomes aleatórios |
| `print a4 letters` | A a Z |
| `print a4 list Ana, Bia, Caio` | seus próprios itens |
| `print a4 animals` | 24 animais ilustrados |
| `print a4 1-500 perpage 100` | 100 por folha (5 folhas) |

Papel: `a3` `a4` `a5` `letter` `legal` `oficio`

| Opção | O que faz |
|---|---|
| `shuffle` | embaralha |
| `zeros` | 01, 02, 03... |
| `landscape` | folha deitada |
| `nolines` | sem o pontilhado |
| `perpage 50` | quantos por folha |
| `-theme natal` | folha com estampa (veja Temas) |
| `-theme ./foto.jpg` | folha com imagem própria (JPG ou PNG) |
| `-title "Texto"` | título no topo da folha ou das cartelas (`-titulo`) |
| `-y` | imprime sem perguntar |
| `-v` | só mostra o PDF |
| `-o arquivo.pdf` | só salva |

Nomes com espaço na lista: use aspas, `print a4 list "Ana Silva, Bia Souza"`.

## Temas e título

Funcionam com qualquer comando: `print a4 1-100 -theme natal`, `print a4 bingo -title "Bingo da Escola"` ou `print a4 bingo -theme ./estampa.jpg -title "Festa"`.

| Tema | Também aceita |
|---|---|
| `-theme christmas` | `natal`, `xmas` |
| `-theme newyear` | `anonovo`, `ano novo`, `reveillon` |
| `-theme ./arquivo.jpg` | qualquer imagem `.jpg`, `.jpeg` ou `.png` do seu PC |

A folha inteira recebe a estampa do tema (as prontas ficam na pasta [temas](temas)) e ela se repete para cobrir qualquer papel. Quando usado junto com um tema pronto, `-title` substitui o título padrão do tema.

## Bingo

Gera as cartelas (todas diferentes e numeradas) e, no fim, os números para recortar, dobrar e sortear.

| Comando | O que faz |
|---|---|
| `print a4 bingo` | números de 1 a 75, 20 cartelas quadradas |
| `print a4 bingo 90 cards 40` | números de 1 a 90, 40 cartelas |
| `print a4 bingo animals` | animais no lugar dos números |
| `print a4 bingo animals 4x4` | cartela maior de animais (o padrão é 3x3) |
| `print a4 bingo -theme natal` | cartelas de Natal |
| `print a4 bingo -title "Bingo da Escola"` | cartelas com título personalizado |
| `print a4 bingo zeros` | números com zero à esquerda (`01`, `02`, `03`...) |
| `print a4 bingo horizontal` | cartela larga (`vertical` para cartela alta) |
| `print a4 bingo 60 4x6` | 4 colunas por 6 linhas |
| `print a4 bingo perpage 2` | 2 cartelas por folha (padrão: 4 no A4) |
| `print a4 bingo nofree` | sem a casa LIVRE no meio |
| `print a4 bingo nonumbers` | só as cartelas |

Com poucos números, a cartela diminui sozinha (5x5, 4x4 ou 3x3). O 6 e o 9 saem sublinhados nos papeizinhos.
`horizontal` muda a cartela; para virar a folha, use `landscape`.

As imagens dos animais ficam na pasta [animais](animais) e vão dentro do executável: para trocar uma, substitua o `.jpg` e compile de novo.

## Instalar

Baixe o arquivo do seu sistema em [Releases](https://github.com/Abraao4raujo/Print-Generator/releases/latest), ou gere todos na pasta `dist/` com `go run ./build`:

| Sistema | Arquivo |
|---|---|
| Windows | `imprime-windows-amd64.exe` |
| Windows ARM | `imprime-windows-arm64.exe` |
| Mac (M1/M2/M3...) | `imprime-darwin-arm64` |
| Mac (Intel) | `imprime-darwin-amd64` |
| Linux | `imprime-linux-amd64` |
| Linux ARM (Raspberry Pi 64 bits) | `imprime-linux-arm64` |

**Windows** (PowerShell):

```powershell
New-Item -ItemType Directory -Force "$env:LOCALAPPDATA\imprime"
Copy-Item .\imprime-windows-amd64.exe "$env:LOCALAPPDATA\imprime\imprime.exe"
[Environment]::SetEnvironmentVariable("Path", [Environment]::GetEnvironmentVariable("Path","User") + ";$env:LOCALAPPDATA\imprime", "User")
```

Para usar com o nome `print` no PowerShell, crie o atalho no seu perfil:

```powershell
New-Item -ItemType Directory -Force (Split-Path $PROFILE)
Add-Content $PROFILE 'Set-Alias print imprime.exe'
```

Feche e abra o terminal. No Prompt de Comando (cmd), use `imprime`. Se o PowerShell disser que a execução de scripts está desabilitada, o atalho não carrega; use `imprime` também. Para imprimir sem abrir nenhuma janela, instale o [SumatraPDF](https://www.sumatrapdfreader.org) (gratuito); sem ele, o imprime usa o leitor de PDF padrão.

**Mac / Linux:**

```sh
chmod +x imprime-*
sudo mv imprime-darwin-arm64 /usr/local/bin/imprime   # troque pelo nome do seu arquivo
```

Atalho `print` (no Mac, `~/.zshrc`; no Linux com bash, `~/.bashrc`):

```sh
echo "alias print=imprime" >> ~/.zshrc
```

No Mac, na primeira vez: `xattr -d com.apple.quarantine /usr/local/bin/imprime` (o arquivo não é assinado pela Apple).

## Compilar você mesmo

```sh
go build -o imprime .   # só para o seu sistema
go run ./build          # os seis executáveis, em dist/
go test ./...           # testes
```

## Licença

[MIT](LICENSE)
