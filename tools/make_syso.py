"""Writes a COFF object with the app icon as a Windows resource.

The Go linker picks up *.syso files in the package folder, so the exe gets
the Clacklet icon in Explorer. Usage: python3 tools/make_syso.py web/icon.ico rsrc_windows_amd64.syso
"""
import struct
import sys


def read_ico(path):
    data = open(path, "rb").read()
    _, typ, count = struct.unpack_from("<HHH", data, 0)
    assert typ == 1, "not an .ico file"
    images = []
    for i in range(count):
        w, h, colors, _, planes, bits, size, offset = struct.unpack_from("<BBBBHHII", data, 6 + 16 * i)
        images.append(dict(w=w, h=h, colors=colors, planes=planes, bits=bits, data=data[offset:offset + size]))
    return images


def build(images):
    lang = 0x0409
    RT_ICON, RT_GROUP_ICON = 3, 14
    group = struct.pack("<HHH", 0, 1, len(images))
    for i, im in enumerate(images, 1):
        group += struct.pack("<BBBBHHIH", im["w"], im["h"], im["colors"], 0, im["planes"] or 1, im["bits"] or 32, len(im["data"]), i)
    # leaves: (type, id, data)
    leaves = [(RT_ICON, i, im["data"]) for i, im in enumerate(images, 1)] + [(RT_GROUP_ICON, 1, group)]

    def dir_header(n):
        return struct.pack("<IIHHHH", 0, 0, 0, 0, 0, n)

    types = [RT_ICON, RT_GROUP_ICON]
    by_type = {t: [l for l in leaves if l[0] == t] for t in types}

    # Layout: root dir, type dirs, name dirs (one per leaf), lang... computed in passes.
    root_size = 16 + 8 * len(types)
    type_dirs_size = sum(16 + 8 * len(by_type[t]) for t in types)
    lang_dirs_size = len(leaves) * (16 + 8)
    entries_off = root_size + type_dirs_size + lang_dirs_size
    data_off = entries_off + 16 * len(leaves)

    out = bytearray()
    relocs = []
    # root
    out += dir_header(len(types))
    off = root_size
    type_dir_offsets = {}
    for t in types:
        type_dir_offsets[t] = off
        out += struct.pack("<II", t, 0x80000000 | off)
        off += 16 + 8 * len(by_type[t])
    # type dirs -> lang dirs
    lang_off = root_size + type_dirs_size
    leaf_lang_dir = {}
    for t in types:
        out += dir_header(len(by_type[t]))
        for leaf in by_type[t]:
            leaf_lang_dir[(leaf[0], leaf[1])] = lang_off
            out += struct.pack("<II", leaf[1], 0x80000000 | lang_off)
            lang_off += 24
    # lang dirs -> data entries
    ordered = [l for t in types for l in by_type[t]]
    for i, leaf in enumerate(ordered):
        out += dir_header(1)
        out += struct.pack("<II", lang, entries_off + 16 * i)
    assert len(out) == entries_off
    # data entries (OffsetToData is an RVA: relocated against the section symbol)
    blobs = bytearray()
    cur = data_off
    for leaf in ordered:
        relocs.append(len(out))
        out += struct.pack("<IIII", cur, len(leaf[2]), 0, 0)
        blob = leaf[2] + b"\0" * ((-len(leaf[2])) % 8)
        blobs += blob
        cur += len(blob)
    out += blobs
    return bytes(out), relocs


def write_coff(section, relocs, path):
    header_size = 20 + 40
    raw_ptr = header_size
    reloc_ptr = raw_ptr + len(section)
    sym_ptr = reloc_ptr + 10 * len(relocs)
    coff = struct.pack("<HHIIIHH", 0x8664, 1, 0, sym_ptr, 1, 0, 0)
    sect = struct.pack("<8sIIIIIIHHI", b".rsrc", 0, 0, len(section), raw_ptr, reloc_ptr, 0, len(relocs), 0, 0x40000040)
    rel = b"".join(struct.pack("<IIH", r, 0, 3) for r in relocs)  # IMAGE_REL_AMD64_ADDR32NB
    sym = struct.pack("<8sIhHBB", b".rsrc", 0, 1, 0, 3, 0)
    strtab = struct.pack("<I", 4)
    open(path, "wb").write(coff + sect + section + rel + sym + strtab)


if __name__ == "__main__":
    section, relocs = build(read_ico(sys.argv[1]))
    write_coff(section, relocs, sys.argv[2])
    print("wrote", sys.argv[2], len(section), "bytes,", len(relocs), "resources")
