#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 525:
a pasta de cartório com aba, fita vermelha, selo dourado e o carimbo
CONFERIDO descendo sobre a folha com as notas reais da demo."""
from PIL import Image, ImageDraw, ImageFont
import os

W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
SERIF_R = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
RAIZ = os.path.join(os.path.dirname(__file__), "..", "assets")


def fonte(caminho, tamanho):
    return ImageFont.truetype(caminho, tamanho)


def cena(carimbo_escala=1.0, carimbo_alpha=255, quadro=0):
    img = Image.new("RGB", (W, H), (61, 44, 28))
    d = ImageDraw.Draw(img, "RGBA")
    # mesa
    for y in range(H):
        tom = int(61 - y * 0.04)
        d.line([(0, y), (W, y)], fill=(tom + 8, tom - 6, tom - 26))
    # pasta de papelão com aba
    d.rounded_rectangle([70, 52, 380, 92], 10, fill=(231, 201, 138))
    d.rounded_rectangle([60, 78, 760, 420], 14, fill=(222, 186, 112), outline=(150, 116, 58), width=3)
    d.text((92, 60), "CARTÓRIO · PASTA Nº 525", font=fonte(SERIF, 16), fill=(74, 52, 25))
    # folha pautada
    d.rectangle([96, 118, 560, 388], fill=(255, 250, 240), outline=(185, 155, 95), width=2)
    for y in range(150, 388, 27):
        d.line([(96, y), (560, y)], fill=(233, 220, 188))
    d.text((118, 128), "Jurídico Pessoal", font=fonte(SERIF, 30), fill=(59, 42, 22))
    linhas = [
        ("Serviços — Estúdio Prisma", "100/100", (46, 107, 52)),
        ("Locação — apto 402", "83/100", (176, 125, 43)),
        ("Assinatura Clube Viva+", "33/100", (168, 50, 50)),
    ]
    y = 182
    for nome, nota, cor in linhas:
        if nota != "33/100":
            d.line([(118, y + 12), (124, y + 18), (136, y + 4)], fill=cor, width=3)
        else:
            d.text((120, y), "!", font=fonte(SERIF, 22), fill=cor)
        d.text((146, y + 2), nome, font=fonte(SERIF_R, 19), fill=(59, 42, 22))
        d.text((462, y), nota, font=fonte(MONO, 21), fill=cor)
        y += 44
    d.text((118, 322), "! multa de 40% · renovação automática", font=fonte(SERIF_R, 16), fill=(168, 50, 50))
    d.text((118, 350), "não substitui um advogado", font=fonte(SERIF_R, 16), fill=(110, 77, 32))
    # fita vermelha (balança de leve a cada quadro)
    import math
    dx = round(3 * math.sin(quadro * 0.9))
    d.rectangle([628, 70, 658, 250], fill=(160, 42, 42))
    d.polygon([(628 + dx, 250), (658 + dx, 250), (643 + dx, 232)], fill=(61, 44, 28))
    d.rectangle([628, 70, 636, 250], fill=(190, 60, 60))
    for k in range(12):
        cor = (168, 50, 50) if k <= quadro else (185, 155, 95)
        d.ellipse([110 + k * 18, 398, 118 + k * 18, 406], fill=cor)
    # selo dourado
    cx, cy, r = 672, 318, 58
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(217, 169, 60), outline=(138, 100, 20), width=4)
    d.ellipse([cx - r + 10, cy - r + 10, cx + r - 10, cy + r - 10], outline=(255, 233, 168), width=2)
    d.text((cx, cy - 26), "fé pública", font=fonte(SERIF_R, 14), fill=(92, 67, 12), anchor="ma")
    d.text((cx, cy - 8), "525", font=fonte(SERIF, 34), fill=(92, 67, 12), anchor="ma")
    d.text((cx, cy + 32), "local & privado", font=fonte(SERIF_R, 11), fill=(92, 67, 12), anchor="ma")
    # carimbo animado
    if carimbo_alpha > 0:
        larg, alt = int(220 * carimbo_escala), int(64 * carimbo_escala)
        carimbo = Image.new("RGBA", (larg, alt), (0, 0, 0, 0))
        cd = ImageDraw.Draw(carimbo)
        cd.rounded_rectangle([3, 3, larg - 4, alt - 4], 10, outline=(168, 50, 50, carimbo_alpha), width=max(2, int(5 * carimbo_escala)))
        cd.text((larg / 2, alt / 2), "CONFERIDO", font=fonte(SERIF, max(10, int(30 * carimbo_escala))),
                fill=(168, 50, 50, carimbo_alpha), anchor="mm")
        carimbo = carimbo.rotate(7, expand=True, resample=Image.BICUBIC)
        img.paste(carimbo, (300, 292), carimbo)
    return img


def main():
    os.makedirs(RAIZ, exist_ok=True)
    cena().save(os.path.join(RAIZ, "print.png"))
    quadros = []
    for i in range(12):
        if i < 5:  # carimbo descendo (grande e claro -> tamanho final)
            escala = 1.7 - i * 0.175
            alpha = 60 + i * 48
        else:  # assentado, com leve respiro
            escala = 1.0
            alpha = 255
        quadros.append(cena(escala, min(alpha, 255), quadro=i))
    quadros[0].save(os.path.join(RAIZ, "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=180, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
