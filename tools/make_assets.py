#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (860x460): placa de Petri sobre
a bancada de azulejos — colônias verdes vivas (mutantes sobreviventes) e
murchas (mortos); no GIF as vivas crescem e as mortas murcham."""
from PIL import Image, ImageDraw, ImageFont
import math
import os

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
W, H = 860, 460
TOTAL, VIVOS = 26, 11  # demo: 15 mortos, 11 sobreviventes


def fonte(tam, negrito=False, mono=False):
    if mono:
        nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf" if negrito
                 else "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]
    else:
        nomes = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf" if negrito
                 else "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"]
    for n in nomes:
        if os.path.exists(n):
            return ImageFont.truetype(n, tam)
    return ImageFont.load_default()


def cena(quadro=99):
    img = Image.new("RGB", (W, H), (207, 227, 221))
    d = ImageDraw.Draw(img)
    # azulejos da bancada
    for x in range(0, W, 54):
        d.line([x, 0, x, H], fill=(168, 200, 191), width=2)
    for y in range(0, H, 54):
        d.line([0, y, W, y], fill=(168, 200, 191), width=2)
    # frascos ao fundo
    for i, (x, cor) in enumerate([(700, (46, 158, 91)), (756, (36, 113, 163)),
                                  (806, (183, 149, 11))]):
        d.rounded_rectangle([x, 388, x + 38, 448], 6, fill=cor, outline=(44, 85, 70), width=3)
        d.rectangle([x + 10, 372, x + 28, 390], fill=(44, 85, 70))
        d.rectangle([x + 6, 408, x + 32, 432], fill=(255, 253, 244))
    # placa de Petri
    cx, cy, r = 252, 238, 196
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(234, 250, 241),
              outline=(127, 179, 163), width=7)
    d.ellipse([cx - r + 20, cy - r + 20, cx + r - 20, cy + r - 20],
              fill=(244, 233, 200), outline=(217, 196, 138), width=3)
    # colônias em espiral (mesma ordem do gráfico: vivas primeiro no GIF crescem)
    crescimento = 1.0 if quadro >= 90 else 0.45 + 0.55 * min(quadro, 10) / 10
    for i in range(TOTAL):
        ang = i * 2.399963
        raio = 22 + 148 * math.sqrt((i + 1) / TOTAL)
        x, y = cx + raio * math.cos(ang), cy + raio * math.sin(ang)
        vivo = i % 5 in (1, 3) or i == 24  # 11 colônias vivas, como na demo
        if vivo:
            rr = 17 * crescimento
            d.ellipse([x - rr, y - rr, x + rr, y + rr], fill=(46, 158, 91),
                      outline=(30, 107, 60), width=3)
            d.ellipse([x - rr * 0.45, y - rr * 0.55, x - rr * 0.05, y - rr * 0.15],
                      fill=(169, 223, 191))
        else:
            rr = 12 * (2 - crescimento) if quadro < 90 else 12
            d.ellipse([x - rr, y - rr, x + rr, y + rr], fill=(154, 147, 138),
                      outline=(110, 103, 94), width=2)
            d.line([x - 6, y - 6, x + 6, y + 6], fill=(110, 103, 94), width=2)
            d.line([x + 6, y - 6, x - 6, y + 6], fill=(110, 103, 94), width=2)
    # etiqueta da placa
    d.rounded_rectangle([500, 52, 822, 180], 8, fill=(255, 253, 244),
                        outline=(127, 179, 163), width=3)
    d.text((524, 82), "ARA 736 · TESTES DE MUTAÇÃO", font=fonte(19, True, True),
           fill=(20, 83, 45))
    d.text((524, 114), "mutation score da demo: 57,7%", font=fonte(17, False, True),
           fill=(30, 107, 60))
    d.text((524, 144), "15 mortos · 11 sobreviventes de 26",
           font=fonte(15, False, True), fill=(74, 93, 84))
    # legenda
    d.ellipse([511, 203, 537, 229], fill=(46, 158, 91), outline=(30, 107, 60), width=3)
    d.text((548, 216), "colônia viva = mutante sobreviveu", font=fonte(16),
           fill=(20, 83, 45), anchor="lm")
    d.ellipse([513, 241, 535, 263], fill=(154, 147, 138), outline=(110, 103, 94), width=2)
    d.text((548, 252), "colônia murcha = algum caso matou", font=fonte(16),
           fill=(20, 83, 45), anchor="lm")
    d.text((500, 300), "Sobreviventes: fronteira e", font=fonte(17, True), fill=(20, 83, 45))
    d.text((500, 328), "constante ±1 — faltam casos", font=fonte(17, True), fill=(20, 83, 45))
    d.text((500, 356), "exatamente no limite.", font=fonte(17, True), fill=(20, 83, 45))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(quadro=99).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(q) for q in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=240, loop=0)
    print("print.png e demo.gif gerados")


if __name__ == "__main__":
    main()
