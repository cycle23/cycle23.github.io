"""Prune GeneralUser-GS.sf2 to only the requested bank-0 presets.

Preserves exact RIFF/sfbk structure, modulators, generators, loop points,
and stereo sample links (wSampleLink) while copying only referenced smpl data.
"""

from __future__ import annotations

import os
import struct
import sys

KEEP_BANK0_PRESETS = {0, 40, 42, 43, 45, 46, 47, 52, 53, 91}
# SF2 generator IDs
GEN_INSTRUMENT = 41
GEN_SAMPLE_ID = 53
GEN_SAMPLE_MODES = 54
# SF2 sample link flags
SF_MONO = 1
SF_RIGHT = 2
SF_LEFT = 4
SF_LINKED = 8
ROM_FLAG = 0x8000


def parse_chunks(buf: bytes, start: int, end: int) -> list[tuple[bytes, bytes]]:
    out = []
    pos = start
    while pos + 8 <= end:
        cid = buf[pos : pos + 4]
        sz = struct.unpack_from("<I", buf, pos + 4)[0]
        payload = buf[pos + 8 : pos + 8 + sz]
        out.append((cid, payload))
        pos += 8 + sz + (sz & 1)
    return out


def make_chunk(cid: bytes, data: bytes) -> bytes:
    pad = b"\x00" if (len(data) & 1) else b""
    return cid + struct.pack("<I", len(data)) + data + pad


def make_list(ltype: bytes, items: list[bytes]) -> bytes:
    body = ltype + b"".join(items)
    return make_chunk(b"LIST", body)


def prune_sf2(src_path: str, dst_path: str, keep_presets: set[int]) -> None:
    raw = open(src_path, "rb").read()
    assert raw[0:4] == b"RIFF" and raw[8:12] == b"sfbk", "Not a valid SF2 file"

    info_bytes = None
    smpl_data = b""
    sm24_data = b""
    pdta: dict[bytes, bytes] = {}

    for cid, payload in parse_chunks(raw, 12, len(raw)):
        if cid != b"LIST":
            continue
        ltype = payload[0:4]
        if ltype == b"INFO":
            info_bytes = payload[4:]
        elif ltype == b"sdta":
            for sc, sp in parse_chunks(payload, 4, len(payload)):
                if sc == b"smpl":
                    smpl_data = sp
                elif sc == b"sm24":
                    sm24_data = sp
        elif ltype == b"pdta":
            for sc, sp in parse_chunks(payload, 4, len(payload)):
                pdta[sc] = sp

    phdr = pdta[b"phdr"]
    pbag = pdta[b"pbag"]
    pmod = pdta[b"pmod"]
    pgen = pdta[b"pgen"]
    inst = pdta[b"inst"]
    ibag = pdta[b"ibag"]
    imod = pdta[b"imod"]
    igen = pdta[b"igen"]
    shdr = pdta[b"shdr"]

    n_phdr = len(phdr) // 38 - 1
    n_inst = len(inst) // 22 - 1
    n_shdr = len(shdr) // 46 - 1

    # 1. Select bank-0 presets and collect referenced instruments.
    kept_preset_idxs = []
    used_insts: set[int] = set()
    for i in range(n_phdr):
        preset, bank, b0 = struct.unpack_from("<HHH", phdr, i * 38 + 20)
        b1 = struct.unpack_from("<H", phdr, (i + 1) * 38 + 24)[0]
        if bank == 0 and preset in keep_presets:
            kept_preset_idxs.append(i)
            for b in range(b0, b1):
                g0 = struct.unpack_from("<H", pbag, b * 4)[0]
                g1 = struct.unpack_from("<H", pbag, (b + 1) * 4)[0]
                for g in range(g0, g1):
                    op, val = struct.unpack_from("<HH", pgen, g * 4)
                    if op == GEN_INSTRUMENT:
                        used_insts.add(val)

    # 2. Collect referenced samples (and their stereo link partners!).
    used_samples: set[int] = set()
    for ii in sorted(used_insts):
        b0 = struct.unpack_from("<H", inst, ii * 22 + 20)[0]
        b1 = struct.unpack_from("<H", inst, (ii + 1) * 22 + 20)[0]
        for b in range(b0, b1):
            g0 = struct.unpack_from("<H", ibag, b * 4)[0]
            g1 = struct.unpack_from("<H", ibag, (b + 1) * 4)[0]
            for g in range(g0, g1):
                op, val = struct.unpack_from("<HH", igen, g * 4)
                if op == GEN_SAMPLE_ID and val < n_shdr:
                    used_samples.add(val)

    # Expand stereo-linked partners
    expanded = set(used_samples)
    queue = list(used_samples)
    while queue:
        si = queue.pop()
        link = struct.unpack_from("<H", shdr, si * 46 + 42)[0]
        stype = struct.unpack_from("<H", shdr, si * 46 + 44)[0]
        if (stype & (SF_RIGHT | SF_LEFT | SF_LINKED)) and not (stype & ROM_FLAG):
            if link < n_shdr and link not in expanded:
                expanded.add(link)
                queue.append(link)
    used_samples = expanded

    inst_map = {old: new for new, old in enumerate(sorted(used_insts))}
    samp_map = {old: new for new, old in enumerate(sorted(used_samples))}

    # 3. Rebuild smpl (+ optional sm24) and shdr.
    new_smpl = bytearray()
    new_shdr = bytearray()
    # SF2 spec recommends 46 zero samples between distinct sample waveforms.
    ZERO_PAD_SAMPLES = 46

    for old_s in sorted(used_samples):
        rec = bytearray(shdr[old_s * 46 : (old_s + 1) * 46])
        start, end, loop_s, loop_e, sr, pitch, corr, link, stype = struct.unpack_from(
            "<IIIIIBBHH", rec, 20
        )
        new_start = len(new_smpl) // 2
        seg_bytes = smpl_data[start * 2 : end * 2]
        n_samp = len(seg_bytes) // 2
        new_smpl.extend(seg_bytes)
        new_smpl.extend(b"\x00\x00" * ZERO_PAD_SAMPLES)
        new_end = new_start + n_samp
        new_loop_s = new_start + (loop_s - start)
        new_loop_e = new_start + (loop_e - start)
        # Clamp loop points cleanly within [new_start, new_end]
        new_loop_s = max(new_start, min(new_end, new_loop_s))
        new_loop_e = max(new_loop_s, min(new_end, new_loop_e))
        new_link = samp_map.get(link, 0) if (stype & (SF_RIGHT | SF_LEFT | SF_LINKED)) else 0
        struct.pack_into(
            "<IIIIIBBHH",
            rec,
            20,
            new_start,
            new_end,
            new_loop_s,
            new_loop_e,
            sr,
            pitch,
            corr,
            new_link,
            stype,
        )
        new_shdr.extend(rec)

    # Terminal EOS record for shdr
    eos_shdr = bytearray(46)
    eos_shdr[0:3] = b"EOS"
    new_shdr.extend(eos_shdr)

    # 4. Rebuild inst / ibag / imod / igen
    new_inst = bytearray()
    new_ibag = bytearray()
    new_imod = bytearray()
    new_igen = bytearray()

    for old_i in sorted(used_insts):
        name = inst[old_i * 22 : old_i * 22 + 20]
        b0 = struct.unpack_from("<H", inst, old_i * 22 + 20)[0]
        b1 = struct.unpack_from("<H", inst, (old_i + 1) * 22 + 20)[0]
        new_inst.extend(name + struct.pack("<H", len(new_ibag) // 4))
        for b in range(b0, b1):
            g0, m0 = struct.unpack_from("<HH", ibag, b * 4)
            g1, m1 = struct.unpack_from("<HH", ibag, (b + 1) * 4)
            new_ibag.extend(struct.pack("<HH", len(new_igen) // 4, len(new_imod) // 10))
            for g in range(g0, g1):
                op, val = struct.unpack_from("<HH", igen, g * 4)
                if op == GEN_SAMPLE_ID:
                    val = samp_map[val]
                new_igen.extend(struct.pack("<HH", op, val))
            for m in range(m0, m1):
                new_imod.extend(imod[m * 10 : (m + 1) * 10])

    new_inst.extend(b"EOI" + b"\x00" * 17 + struct.pack("<H", len(new_ibag) // 4))
    new_ibag.extend(struct.pack("<HH", len(new_igen) // 4, len(new_imod) // 10))
    new_imod.extend(b"\x00" * 10)
    new_igen.extend(b"\x00" * 4)

    # 5. Rebuild phdr / pbag / pmod / pgen
    new_phdr = bytearray()
    new_pbag = bytearray()
    new_pmod = bytearray()
    new_pgen = bytearray()

    for old_p in kept_preset_idxs:
        rec = bytearray(phdr[old_p * 38 : (old_p + 1) * 38])
        b0 = struct.unpack_from("<H", phdr, old_p * 38 + 24)[0]
        b1 = struct.unpack_from("<H", phdr, (old_p + 1) * 38 + 24)[0]
        struct.pack_into("<H", rec, 24, len(new_pbag) // 4)
        new_phdr.extend(rec)
        for b in range(b0, b1):
            g0, m0 = struct.unpack_from("<HH", pbag, b * 4)
            g1, m1 = struct.unpack_from("<HH", pbag, (b + 1) * 4)
            new_pbag.extend(struct.pack("<HH", len(new_pgen) // 4, len(new_pmod) // 10))
            for g in range(g0, g1):
                op, val = struct.unpack_from("<HH", pgen, g * 4)
                if op == GEN_INSTRUMENT:
                    val = inst_map[val]
                new_pgen.extend(struct.pack("<HH", op, val))
            for m in range(m0, m1):
                new_pmod.extend(pmod[m * 10 : (m + 1) * 10])

    eop = bytearray(38)
    eop[0:3] = b"EOP"
    struct.pack_into("<H", eop, 24, len(new_pbag) // 4)
    new_phdr.extend(eop)
    new_pbag.extend(struct.pack("<HH", len(new_pgen) // 4, len(new_pmod) // 10))
    new_pmod.extend(b"\x00" * 10)
    new_pgen.extend(b"\x00" * 4)

    info_list = make_chunk(b"LIST", b"INFO" + (info_bytes or make_chunk(b"ifil", struct.pack("<HH", 2, 1))))
    sdta_list = make_list(b"sdta", [make_chunk(b"smpl", bytes(new_smpl))])
    pdta_list = make_list(
        b"pdta",
        [
            make_chunk(b"phdr", bytes(new_phdr)),
            make_chunk(b"pbag", bytes(new_pbag)),
            make_chunk(b"pmod", bytes(new_pmod)),
            make_chunk(b"pgen", bytes(new_pgen)),
            make_chunk(b"inst", bytes(new_inst)),
            make_chunk(b"ibag", bytes(new_ibag)),
            make_chunk(b"imod", bytes(new_imod)),
            make_chunk(b"igen", bytes(new_igen)),
            make_chunk(b"shdr", bytes(new_shdr)),
        ],
    )
    out = b"RIFF" + struct.pack("<I", 4 + len(info_list) + len(sdta_list) + len(pdta_list)) + b"sfbk" + info_list + sdta_list + pdta_list
    os.makedirs(os.path.dirname(dst_path), exist_ok=True)
    with open(dst_path, "wb") as f:
        f.write(out)

    print(
        f"Pruned {os.path.basename(src_path)} -> {os.path.basename(dst_path)}: "
        f"{len(kept_preset_idxs)} presets, {len(used_insts)} insts, {len(used_samples)} samples, "
        f"{len(out)/1048576:.2f} MB (was {len(raw)/1048576:.2f} MB)"
    )


if __name__ == "__main__":
    src = sys.argv[1]
    dst = sys.argv[2]
    prune_sf2(src, dst, KEEP_BANK0_PRESETS)
