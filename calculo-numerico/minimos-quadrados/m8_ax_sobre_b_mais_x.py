import numpy as np
import matplotlib.pyplot as plt

a_real, b_real = 10.0, 2.0
x = np.array([0.5, 1.0, 2.0, 3.0, 4.5, 6.0])
rng = np.random.default_rng(8)
y = a_real*x/(b_real + x) * (1 + 0.02*rng.normal(size=x.size))

Y = 1/y
X = np.column_stack((np.ones_like(x), 1/x))
print("Sistema impossível X*c = Y\nX =\n", X, "\nY =", Y)

c = np.linalg.solve(X.T @ X, X.T @ Y)

a = 1/c[0]
b = c[1]/c[0]
print(f"\nc[0] = {c[0]:.4f}, c[1] = {c[1]:.4f}")
print(f"a = {a:.4f} (real: {a_real})")
print(f"b = {b:.4f} (real: {b_real})")

print("Erro quadrático em y:", np.sum((a*x/(b + x) - y)**2))

x_graf = np.linspace(x.min(), x.max(), 100)
plt.plot(x, y, 'o', label="dados")
plt.plot(x_graf, a*x_graf/(b + x_graf), label="ajuste")
plt.title("y = a*x/(b + x)")
plt.legend()
plt.show()
