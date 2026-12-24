#!/usr/bin/env python3
"""Writes the benchmark inputs: orders.cbor (made-up café orders) and
cose_key.cbor (a P-256 public key as WebAuthn sends it). Needs `cbor2`."""
import os
import random

import cbor2

HERE = os.path.dirname(os.path.abspath(__file__))
ITEMS = ["café latté", "croissant", "bagel Saint-Viateur", "chocolatine", "poutine", "thé glacé", "tourtière"]
CITIES = ["Montréal", "Québec", "Laval", "Longueuil", "Gatineau", "Trois-Rivières"]

r = random.Random(514)
orders = []
for i in range(800):
    lines = [
        {"item": r.choice(ITEMS), "qty": r.randint(1, 4), "cents": r.randint(199, 1999)}
        for _ in range(r.randint(1, 5))
    ]
    subtotal = sum(l["qty"] * l["cents"] for l in lines)
    orders.append({
        "id": 1000 + i,
        "city": r.choice(CITIES),
        "paid": r.random() < 0.9,
        "note": None if r.random() < 0.7 else "sans sucre, s'il vous plaît",
        "token": r.randbytes(16),
        "lines": lines,
        "subtotal": subtotal,
        "qst": subtotal * 0.09975 / 100,
    })

with open(os.path.join(HERE, "orders.cbor"), "wb") as f:
    f.write(cbor2.dumps({"orders": orders}))
with open(os.path.join(HERE, "cose_key.cbor"), "wb") as f:
    f.write(cbor2.dumps({1: 2, 3: -7, -1: 1, -2: r.randbytes(32), -3: r.randbytes(32)}))
