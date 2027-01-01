import sys

assert sys.version_info[:3] == (3, 11, 9), sys.version
print("PASS", sys.version.split()[0])
