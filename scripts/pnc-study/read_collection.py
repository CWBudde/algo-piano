#!/usr/bin/env python3
"""Read the pinned Zenodo archive using numeric array stand-ins only."""

import hashlib
import pickle
import zipfile

import numpy as np


class NumberType:
    def __init__(self, dtype, *_):
        if dtype not in ("f8", "c16", "i8", "f4", "i4"):
            raise ValueError(dtype)
        self.code = dtype

    def __setstate__(self, state):
        if state[1] != "<":
            raise ValueError(state)


class Buffer:
    def __init__(self, *_):
        pass

    def __setstate__(self, state):
        version, shape, dtype, fortran, data = state
        if version != 1 or type(data) != bytes or type(dtype) != NumberType:
            raise ValueError("unexpected array")
        self.array = np.frombuffer(data, dtype="<" + dtype.code).reshape(
            shape, order="F" if fortran else "C"
        )


def scalar(dtype, data):
    if type(dtype) != NumberType or type(data) != bytes:
        raise ValueError("unexpected scalar")
    return np.frombuffer(data, dtype="<" + dtype.code).item()


class ArchiveReader(pickle.Unpickler):
    def find_class(self, module, name):
        return {
            ("numpy.core.multiarray", "_reconstruct"): Buffer,
            ("numpy.core.multiarray", "scalar"): scalar,
            ("numpy", "ndarray"): Buffer,
            ("numpy", "dtype"): NumberType,
        }[module, name]


def contents(path):
    with open(path, "rb") as f:
        if (
            hashlib.file_digest(f, "md5").hexdigest()
            != "305201853f771ea5282ccbf3f90e6da9"
        ):
            raise ValueError("expected Zenodo 7620389 v1")
    with zipfile.ZipFile(path) as z:
        for folder in ("DiskPiano", "RealPianos", "DigitalPianos.pickle"):
            (name,) = [
                n
                for n in z.namelist()
                if n.startswith(folder + "/") and n.endswith(".pickle")
            ]
            with z.open(name) as f:
                rows = ArchiveReader(f).load()
                for r in rows:
                    yield {
                        k: v.array if isinstance(v, Buffer) else v for k, v in r.items()
                    }


if __name__ == "__main__":
    import sys

    for r in contents(sys.argv[1]):
        print(
            *(
                f"{k}={v.shape if isinstance(v, np.ndarray) and v.size > 30 else v}"
                for k, v in r.items()
            )
        )
