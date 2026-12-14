import numpy as np
from math import erf, sqrt

mu = 5
sigma = 1.5


def f(x):
    c = 1/(sigma*np.sqrt(2*np.pi))
    return c*np.exp(-0.5*((x - mu)/sigma)**2)


def simpson13(a, b, n):
    h = (b - a)/(2*n)
    x = np.linspace(a, b, 2*n + 1)
    y = f(x)

    I = 0
    for i in range(n):
        I = I + y[2*i] + 4*y[2*i+1] + y[2*i+2]
    return (h/3)*I


def simpson38(a, b, n):
    h = (b - a)/(3*n)
    x = np.linspace(a, b, 3*n + 1)
    y = f(x)

    I = 0
    for i in range(n):
        I = I + y[3*i] + 3*y[3*i+1] + 3*y[3*i+2] + y[3*i+3]
    return (3*h/8)*I


a = 6
b = 8

print("Item 1 - 6 subintervalos")
print("  Simpson 1/3 (n = 3):", simpson13(a, b, 3))
print("  Simpson 3/8 (n = 2):", simpson38(a, b, 2))

I13 = simpson13(a, b, 9)
I38 = simpson38(a, b, 6)

exato = 0.5*(erf((b - mu)/(sigma*sqrt(2))) - erf((a - mu)/(sigma*sqrt(2))))

print("\nItem 2 - 18 subintervalos")
print(f"  Simpson 1/3 (n = 9): P = {I13:.10f}   erro = {abs(I13 - exato):.3e}")
print(f"  Simpson 3/8 (n = 6): P = {I38:.10f}   erro = {abs(I38 - exato):.3e}")
print(f"\nItem 3 - valor exato:  P = {exato:.10f}  ({100*exato:.2f} %)")

if abs(I13 - exato) < abs(I38 - exato):
    print("  Simpson 1/3 chegou mais perto do valor exato.")
else:
    print("  Simpson 3/8 chegou mais perto do valor exato.")
