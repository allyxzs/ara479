#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) a partir da saída
real de `./ara479 demo --json` — nenhum valor é digitado à mão aqui.
Uso: python3 tools/gerar_assets.py
"""
import json
import subprocess
import sys
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif{}.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono{}.ttf"


def fonte(modelo, tamanho, negrito=False):
    return ImageFont.truetype(modelo.format("-Bold" if negrito else ""), tamanho)


def brl(v):
    s = f"{v:,.2f}".replace(",", "X").replace(".", ",").replace("X", ".")
    return f"R$ {s}"


def carimbo(img, centro, rotulo, valor, cor, angulo=-7):
    camada = Image.new("RGBA", (300, 96), (0, 0, 0, 0))
    d = ImageDraw.Draw(camada)
    d.rounded_rectangle([6, 10, 294, 86], radius=8, outline=cor + (225,), width=4)
    d.text((150, 30), rotulo, font=fonte(MONO, 15), fill=cor + (225,), anchor="mm")
    d.text((150, 60), valor, font=fonte(MONO, 27, True), fill=cor + (235,), anchor="mm")
    camada = camada.rotate(angulo, expand=True, resample=Image.BICUBIC)
    img.paste(camada, (centro[0] - camada.width // 2, centro[1] - camada.height // 2), camada)


def quadro(demo, linhas_visiveis, com_carimbos):
    img = Image.new("RGB", (W, H), (26, 66, 48))  # feltro verde da mesa
    d = ImageDraw.Draw(img)
    for x in range(0, W, 6):  # textura do feltro
        d.line([(x, 0), (x + 3, H)], fill=(23, 60, 44))
    d.rounded_rectangle([26, 22, 800, 442], radius=14, fill=(16, 66, 40))  # capa
    d.rounded_rectangle([38, 14, 792, 434], radius=10, fill=(243, 233, 200))  # página
    for y in range(58, 434, 28):  # pautas
        d.line([(38, y), (792, y)], fill=(185, 196, 163))
    d.line([(104, 14), (104, 434)], fill=(196, 106, 90), width=2)  # margem
    for y in range(44, 434, 46):  # furos da espiral
        d.ellipse([52, y, 70, y + 18], fill=(32, 64, 47), outline=(203, 189, 141), width=2)

    d.rectangle([122, 30, 400, 86], outline=(30, 92, 58), width=3)
    d.rectangle([127, 35, 395, 81], outline=(30, 92, 58), width=1)
    d.text((261, 50), "BANCO ARA", font=fonte(SERIF, 24, True), fill=(20, 83, 45), anchor="mm")
    d.text((261, 73), "AGÊNCIA 479 · CADERNETA", font=fonte(MONO, 12), fill=(122, 100, 48), anchor="mm")
    d.text((122, 104), "479 Juros", font=fonte(SERIF, 36, True), fill=(30, 58, 95))
    d.text((122, 148), "Cada mês carimbado, cada real explicado.",
           font=fonte(SERIF, 15), fill=(90, 74, 42))

    c = demo["composto"]
    d.text((122, 186), "Depósito R$ 10.000,00 · 0,80%/mês", font=fonte(MONO, 15), fill=(36, 52, 71))
    d.text((122, 210), "aporte R$ 500,00/mês · 24 meses", font=fonte(MONO, 15), fill=(36, 52, 71))
    d.text((122, 234), "inflação 0,40%/mês", font=fonte(MONO, 15), fill=(36, 52, 71))

    # livro de lançamentos (valores reais da demo)
    marcos = [l for l in c["tabela"] if l["mes"] in (1, 6, 12, 18, 24)]
    d.text((452, 44), "LANÇAMENTOS", font=fonte(MONO, 14, True), fill=(122, 100, 48))
    d.text((452, 68), "mês      saldo        saldo real", font=fonte(MONO, 14), fill=(107, 87, 38))
    for i, l in enumerate(marcos[:linhas_visiveis]):
        y = 96 + i * 30
        d.text((466, y), f"{l['mes']:>3}  {brl(l['saldo']):>13}  {brl(l['saldo_real']):>13}",
               font=fonte(MONO, 16), fill=(30, 58, 95))

    if linhas_visiveis >= len(marcos):
        p, s = demo["comparacao"]["price"], demo["comparacao"]["sac"]
        d.text((452, 262), "FINANCIAMENTO R$ 300.000 · 0,85% · 360×",
               font=fonte(MONO, 14, True), fill=(122, 100, 48))
        d.text((452, 290), f"Price {brl(p['primeira_prestacao'])}/mês fixo",
               font=fonte(MONO, 16), fill=(36, 52, 71))
        d.text((452, 318), f"SAC {brl(s['primeira_prestacao'])} → {brl(s['ultima_prestacao'])}",
               font=fonte(MONO, 16), fill=(36, 52, 71))
        d.text((452, 346), f"SAC economiza {brl(demo['comparacao']['economia_juros_sac'])}",
               font=fonte(MONO, 16, True), fill=(20, 83, 45))

    if com_carimbos:
        carimbo(img, (262, 310), "SALDO FINAL · CONFERIDO", brl(c["saldo_final"]), (163, 51, 39))
        carimbo(img, (262, 398), "SALDO REAL (SEM INFLAÇÃO)", brl(c["saldo_real"]), (122, 59, 143), angulo=4)
    return img


def main():
    saida = subprocess.run(["go", "run", ".", "demo", "--json"], cwd=RAIZ,
                           capture_output=True, text=True, check=True)
    demo = json.loads(saida.stdout)
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)

    final = quadro(demo, 5, True)
    final.save(assets / "print.png")

    quadros = [quadro(demo, 0, False)]
    for n in range(1, 6):
        quadros.append(quadro(demo, n, False))
    quadros.append(quadro(demo, 5, True))
    quadros.append(final)
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=[700, 650, 650, 650, 650, 900, 1600, 1600], loop=0)
    print("assets/print.png e assets/demo.gif gerados da demo real:",
          brl(demo["composto"]["saldo_final"]))


if __name__ == "__main__":
    sys.exit(main())
