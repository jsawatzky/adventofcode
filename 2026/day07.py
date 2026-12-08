from z3 import *
import re

set_option(rational_to_decimal=True)

pattern1 = re.compile(r'(?P<l1>[A-Z]+) is at (?P<x>-?[0-9]+),(?P<y>-?[0-9]+)')
pattern2 = re.compile(r'(?P<l1>[A-Z]+) is (?P<x>[\-+]?[0-9]+),(?P<y>[\-+]?[0-9]+) from (?P<l2>[A-Z]+)')
pattern3 = re.compile(r'(?P<l1>[A-Z]+) is between (?P<l2>[A-Z]+) and (?P<l3>[A-Z]+)')

with open('inputs/day07.txt') as f:
    directions = f.readlines()

xs = Solver()
ys = Solver()

for d in directions:
    match = pattern1.match(d)
    if match:
        l1 = Real(match.group("l1"))
        xs.add(l1 == int(match.group("x")))
        ys.add(l1 == int(match.group("y")))
        continue
    match = pattern2.match(d)
    if match:
        l1 = Real(match.group("l1"))
        l2 = Real(match.group("l2"))
        xs.add(l1-l2 == int(match.group("x")))
        ys.add(l1-l2 == int(match.group("y")))
        continue
    match = pattern3.match(d)
    if match:
        l1 = Real(match.group("l1"))
        l2 = Real(match.group("l2"))
        l3 = Real(match.group("l3"))
        xs.add(l2+l3-2*l1 == 0)
        ys.add(l2+l3-2*l1 == 0)
        continue

if xs.check() == sat and ys.check() == sat:
    print(f"Part 2: {xs.model()[Real('X')]},{ys.model()[Real('X')]}")