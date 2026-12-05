"""Independent RFC 9162 reference for the merkle package's golden tests.

It transcribes the recursive definitions of RFC 9162 section 2.1 (MTH,
PATH and SUBPROOF) with hashlib's SHA-256 and shares no code with the Go
package, which stores levels and verifies with the RFC's iterative
algorithms instead. Leaf i is the UTF-8 bytes of "leaf i". Regenerate the
golden file from the merkle directory with:

    python3 testdata/rfc9162.py > testdata/rfc9162.golden

Each output line is "n root paths proofs" for n = 0 to N:
  root   = MTH(D[0:n])
  paths  = digest of PATH(m, D[0:n]) for m = 0 .. n-1
  proofs = digest of PROOF(m, D[0:n]) for m = 1 .. n-1
A digest is SHA-256 over every proof in order, each written as one byte
holding its length followed by its hashes. All values are hex.
"""

import hashlib
from functools import cache

N = 300


def leaf(i):
    return f"leaf {i}".encode()


def largest_power_of_two_below(n):
    k = 1
    while 2 * k < n:
        k *= 2
    return k


@cache
def mth(lo, hi):
    """MTH(D[lo:hi]), section 2.1.1."""
    n = hi - lo
    if n == 0:
        return hashlib.sha256(b"").digest()
    if n == 1:
        return hashlib.sha256(b"\x00" + leaf(lo)).digest()
    k = largest_power_of_two_below(n)
    return hashlib.sha256(b"\x01" + mth(lo, lo + k) + mth(lo + k, hi)).digest()


def path(m, lo, hi):
    """PATH(m, D[lo:hi]), section 2.1.3.1; m counts from lo."""
    n = hi - lo
    if n == 1:
        return []
    k = largest_power_of_two_below(n)
    if m < k:
        return path(m, lo, lo + k) + [mth(lo + k, hi)]
    return path(m - k, lo + k, hi) + [mth(lo, lo + k)]


def subproof(m, lo, hi, b):
    """SUBPROOF(m, D[lo:hi], b), section 2.1.4.1; m counts from lo."""
    n = hi - lo
    if m == n:
        return [] if b else [mth(lo, hi)]
    k = largest_power_of_two_below(n)
    if m <= k:
        return subproof(m, lo, lo + k, b) + [mth(lo + k, hi)]
    return subproof(m - k, lo + k, hi, False) + [mth(lo, lo + k)]


def digest(proofs):
    h = hashlib.sha256()
    for p in proofs:
        h.update(bytes([len(p)]))
        for x in p:
            h.update(x)
    return h.hexdigest()


for n in range(N + 1):
    paths = [path(m, 0, n) for m in range(n)]
    proofs = [subproof(m, 0, n, True) for m in range(1, n)]
    print(n, mth(0, n).hex(), digest(paths), digest(proofs))
