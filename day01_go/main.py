#! /usr/bin/env python3

import sys
import os
import re
import itertools

def part1(data):
    m = {}
    for n in data:
        if n not in m:
            m[n] = 1
        m[n] += 1
    counts = list(m.keys())
    counts.sort(key=lambda x: m[x], reverse=True)
    return counts[0] * counts[1] * counts[2]

def part2(data):
    m = {}
    for n in data:
        if n not in m:
            m[n] = 1
        m[n] += 1
    counts = list(m.keys())
    counts.sort(key=lambda x: m[x])
    return counts[0] * counts[1] * counts[2]

if __name__ == "__main__":
    filename = "sample"
    if len(sys.argv) > 1:
        print(sys.argv)
        if sys.argv[1] == "-s":
            filename = "sample"
        elif sys.argv[1] == "-i":
            filename = "input"
        else:
            filename = sys.argv[1]

    file = f"data/{filename}.txt"

    f = open(file)
    lines = f.readlines()
    data = [int(l) for l in lines]
    print(part1(data))
    print(part2(data))