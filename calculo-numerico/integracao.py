import numpy as np


def f(x):
    return 1/x


def trapezio(a, b, n):
    h = (b - a)/n
    x = np.linspace(a, b, n + 1)
    y = f(x)

    I = 0
    for i in range(n):
        I = I + y[i] + y[i+1]
    return (h/2)*I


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


def n_trapezio(a, b, M2, tol):
    return int(np.ceil(np.sqrt((b - a)**3*M2/(12*tol))))


def n_simpson13(a, b, M4, tol):
    return int(np.ceil(((b - a)**5*M4/(2880*tol))**0.25))


def n_simpson38(a, b, M4, tol):
    return int(np.ceil(((b - a)**5*M4/(6480*tol))**0.25))


if __name__ == "__main__":
    a = 1
    b = 3
    exato = np.log(3)
    print("Integral de 1/x em [1, 3]   (exato = ln 3 =", exato, ")")
    print("Trapézio    n=4:", trapezio(a, b, 4))
    print("Simpson 1/3 n=2:", simpson13(a, b, 2))
    print("Simpson 3/8 n=1:", simpson38(a, b, 1))

    a, b = 1, 5
    n = n_simpson13(a, b, M4=24, tol=1e-4)
    I = simpson13(a, b, n)
    print("\nn mínimo (Simpson 1/3, erro <= 1e-4):", n)
    print("conta da aula (24*2**5/(90e-4))**0.25 =", (24*2**5/(90e-4))**0.25)
    print("Integral =", I, " erro real =", abs(I - np.log(5)))
    print("n trapézio (M2 = 2):", n_trapezio(a, b, 2, 1e-4),
          "  n Simpson 3/8:", n_simpson38(a, b, 24, 1e-4))
