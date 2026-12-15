#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) do ARA 916 com PIL.
Cena: bancada de laboratório; o GIF faz as bolhas subirem nos frascos."""
import math
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
W, H = 820, 460


def fonte(tam):
    for caminho in ("/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf",
                    "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"):
        try:
            return ImageFont.truetype(caminho, tam)
        except OSError:
            continue
    return ImageFont.load_default()


def frasco(d, cx, nivel, cor, rotulo, quadro):
    topo, base = 150, 378
    d.polygon([(cx - 26, topo), (cx + 26, topo), (cx + 98, base), (cx - 98, base)],
              fill="#ffffff", outline="#5a6b4a", width=3)
    y = base - nivel
    largura = 2 * (26 + (y - topo) / (base - topo) * 72) - 6
    d.polygon([(cx - largura / 2, y), (cx + largura / 2, y), (cx + 94, base), (cx - 94, base)], fill=cor)
    for i in range(9):
        bx = cx - 46 + (i * 37) % 92
        by = base - 14 - ((quadro * 22 + i * 31) % max(20, int(nivel) - 24))
        r = 4 + (i % 3) * 2
        if by > y + 8:
            d.ellipse([bx - r, by - r, bx + r, by + r], fill="#ffffff")
    d.text((cx, base + 30), rotulo, font=fonte(18), fill="#2e4023", anchor="mm")


def cena(quadro=0):
    img = Image.new("RGB", (W, H), "#eef2e4")
    d = ImageDraw.Draw(img)
    d.text((W // 2, 40), "ARA 916 · Descoberta Científica", font=fonte(30), fill="#2e4023", anchor="mm")
    d.text((W // 2, 74), "dados simulados rotulados · Cohen d = 4,71 · p (Welch) = 1,93e-07",
           font=fonte(17), fill="#5a6b4a", anchor="mm")
    # caderno de campo ao fundo
    d.rounded_rectangle([300, 96, 520, 150], 6, fill="#fffdf4", outline="#b9c4a4", width=2)
    d.rectangle([300, 96, 312, 150], fill="#c46b7a")
    for i, txt in enumerate(["H1 apoiada (simulação)", "H2 testando · H3 proposta"]):
        d.text((322, 112 + i * 22), txt, font=fonte(14), fill="#2e4023")
    frasco(d, 225, 128, "#7aa5c4", "controle 11,38 ± 1,06", quadro)
    frasco(d, 595, 185, "#c46b7a", "tratamento 16,38 ± 1,06", quadro + 3)
    d.rectangle([50, 378, W - 50, 398], fill="#8a6b42")
    d.text((W // 2, H - 24), "bancada de laboratório · nível do líquido = média do grupo",
           font=fonte(14), fill="#5a6b4a", anchor="mm")
    return img


def main():
    assets = RAIZ / "assets"
    assets.mkdir(exist_ok=True)
    cena(4).save(assets / "print.png")
    quadros = [cena(q) for q in range(12)]
    quadros[0].save(assets / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=180, loop=0)
    print("assets gerados:", assets / "print.png", assets / "demo.gif")


if __name__ == "__main__":
    main()
