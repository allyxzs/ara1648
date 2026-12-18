#!/usr/bin/env python3
"""Generate print.png and demo.gif for ARA 1648 (PIL only, offline, deterministic)."""
import os, math
from PIL import Image, ImageDraw, ImageFont
ROOT=os.path.join(os.path.dirname(os.path.abspath(__file__)),"..")
ACCENT="#22d3ee"; ACCENT2="#818cf8"; KIND="breadboard"
TITLE="Arduino Experiment Planner"; SUB="Breadboard pin map · no hardware needed"; CARDS=[('SENSORS', '4'), ('TOTAL', '90.5 mA'), ('BATTERY', '22.1 h')]
def font(size,bold=False):
    p="/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p,size) if os.path.exists(p) else ImageFont.load_default()
def hx(c): return tuple(int(c[i:i+2],16) for i in (1,3,5))
def frame(t=0.0):
    W,H=1200,750; img=Image.new("RGB",(W,H),(5,10,16)); d=ImageDraw.Draw(img,"RGBA")
    for y in range(H):
        d.line([(0,y),(W,y)],fill=(int(5+8*y/H),int(10+14*y/H),int(16+20*y/H)))
    d.ellipse([-200,-240,440,320],fill=hx(ACCENT)+(52,))
    d.ellipse([840,430,1380,920],fill=hx(ACCENT2)+(42,))
    d.rounded_rectangle([48,36,620,92],28,fill=(255,255,255,18),outline=(255,255,255,45))
    d.text((72,50),"ARA 1648 · "+TITLE,font=font(25,True),fill=(235,248,255))
    for i,lab in enumerate(["EN","PT","ES"]):
        x=930+i*72; d.rounded_rectangle([x,36,x+60,92],28,fill=hx(ACCENT) if i==0 else (255,255,255,20))
        d.text((x+16,52),lab,font=font(20,True),fill=(4,18,24) if i==0 else (220,240,250))
    d.text((52,118),SUB,font=font(30,True),fill=(240,250,255))
    d.rounded_rectangle([48,180,700,690],32,fill=(255,255,255,14),outline=(255,255,255,50),width=2)
    if KIND=="graph":
        for gx in range(90,680,40): d.line([(gx,215),(gx,650)],fill=(255,255,255,28),width=1)
        for gy in range(215,660,40): d.line([(85,gy),(665,gy)],fill=(255,255,255,28),width=1)
        d.line([(105,620),(650,255)],fill=hx(ACCENT2),width=6)
        pts=[(120,600),(190,545),(260,500),(330,455),(400,405),(470,360),(540,310),(625,270)]
        for i,(x,y) in enumerate(pts):
            yy=y+int(10*math.sin(t*6.28+i))
            d.line([(x,yy),(x,int(620-(x-105)*365/545))],fill=(248,113,113,190),width=3)
            r=13+(5 if i==4 else 0); d.ellipse([x-r,yy-r,x+r,yy+r],fill=hx(ACCENT),outline=(255,255,255),width=3)
        d.text((105,225),"y = 1.986x + 2.050   R² 0.9988",font=font(27,True),fill=hx(ACCENT))
    elif KIND=="logger":
        chans=[("TEMP °C",[22,23,24,25,24,26,27]),("HUM %",[55,57,54,58,60,59,57]),("hPa",[1012,1011,1010,1010,1009,1008,1008]),("LUX",[300,420,650,800,720,500,350])]
        for ci,(lab,vals) in enumerate(chans):
            y0=225+ci*112
            d.rounded_rectangle([82,y0,666,y0+88],20,fill=(255,255,255,12),outline=hx(ACCENT)+(170,) if ci==1 else (255,255,255,45),width=3 if ci==1 else 1)
            d.text((104,y0+12),lab,font=font(21,True),fill=hx(ACCENT))
            lo,hi=min(vals),max(vals)
            pts=[(250+i*62,y0+66-(v-lo)/max(1,(hi-lo))*42+4*math.sin(t*6.28+i+ci)) for i,v in enumerate(vals)]
            d.line(pts,fill=hx(ACCENT2),width=5,joint="curve")
            for x,y in pts: d.ellipse([x-6,y-6,x+6,y+6],fill=(255,255,255))
    elif KIND=="breadboard":
        d.rounded_rectangle([105,235,650,640],26,fill=(240,248,255,235))
        for r in range(9):
            for c in range(18):
                x=145+c*28; y=275+r*40
                d.ellipse([x-7,y-7,x+7,y+7],fill=(30,41,59,255))
        d.line([(145,275),(145+17*28,275)],fill=(239,68,68),width=7)
        d.line([(145,315),(145+17*28,315)],fill=(37,99,235),width=7)
        wires=[((200,395),(430,275),hx(ACCENT)),((310,475),(540,315),hx(ACCENT2)),((480,555),(620,395),(250,204,21))]
        for (x1,y1),(x2,y2),col in wires:
            d.line([(x1,y1),(x1,y2-60),(x2,y2)],fill=col,width=8,joint="curve")
            d.ellipse([x1-13,y1-13,x1+13,y1+13],fill=col,outline=(255,255,255),width=3)
        d.rounded_rectangle([250,500,470,585],14,fill=(15,23,42,255),outline=hx(ACCENT),width=3)
        d.text((278,526),"DHT22 · D2",font=font(27,True),fill=(255,255,255))
        d.text((112,205),"5V",font=font(22,True),fill=(248,113,113)); d.text((112,245),"GND",font=font(22,True),fill=(96,165,250))
    else: # arm
        import math as m
        a1=m.radians(38+18*math.sin(t*6.28)); a2=m.radians(-55+22*math.cos(t*6.28))
        bx,by=190,600; ex,ey=bx+250*m.cos(a1),by-250*m.sin(a1); wx,wy=ex+205*m.cos(a1+a2),ey-205*m.sin(a1+a2)
        for rr in (150,260,370,455): d.ellipse([bx-rr,by-rr,bx+rr,by+rr],outline=(255,255,255,34),width=2)
        d.line([(90,620),(670,620)],fill=(255,255,255,90),width=4)
        d.rounded_rectangle([130,590,255,650],16,fill=hx(ACCENT2))
        d.line([(bx,by),(ex,ey)],fill=hx(ACCENT),width=30,joint="curve")
        d.line([(ex,ey),(wx,wy)],fill=hx(ACCENT2),width=24,joint="curve")
        for x,y,r in [(bx,by,30),(ex,ey,26),(wx,wy,20)]:
            d.ellipse([x-r,y-r,x+r,y+r],fill=(10,18,24),outline=(255,255,255),width=5)
            d.ellipse([x-7,y-7,x+7,y+7],fill=hx(ACCENT))
        d.line([(wx,wy),(wx+42,wy-30)],fill=(255,255,255),width=8); d.line([(wx,wy),(wx+46,wy+22)],fill=(255,255,255),width=8)
        d.text((430,230),"θ1  θ2  →  (x, y)",font=font(30,True),fill=hx(ACCENT))
    for i,(lab,val) in enumerate(CARDS):
        y=180+i*132
        d.rounded_rectangle([732,y,1152,y+112],28,fill=(255,255,255,18),outline=(255,255,255,45))
        d.text((762,y+18),lab,font=font(19,True),fill=hx(ACCENT))
        d.text((762,y+48),val,font=font(36,True),fill=(255,255,255))
    d.rounded_rectangle([732,576,1152,690],28,fill=hx(ACCENT)+(225,))
    d.text((762,600),"127.0.0.1:16480",font=font(28,True),fill=(4,18,24))
    d.text((762,642),"EN · PT · ES · offline",font=font(21,True),fill=(4,18,24))
    return img
def main():
    os.makedirs(os.path.join(ROOT,"assets"),exist_ok=True)
    frame(0.35).save(os.path.join(ROOT,"assets","print.png"))
    frames=[frame(i/11) for i in range(12)]
    frames[0].save(os.path.join(ROOT,"assets","demo.gif"),save_all=True,append_images=frames[1:],duration=140,loop=0)
    print("assets ok")
if __name__=="__main__": main()
