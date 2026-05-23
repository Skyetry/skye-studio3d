import { useCallback, useEffect, useState } from "react";
import {
  createModel,
  deleteModel,
  getCustomOrders,
  getModels,
  getOrders,
  getUsers,
  updateCustomOrderStatus,
  updateModel,
  updateOrderStatus,
  updateUserRole,
  type AdminCustomOrder,
  type AdminModel,
  type AdminModelInput,
  type AdminOrder,
  type AdminUser,
} from "./api/adminApi";

type Tab = "users" | "orders" | "custom" | "models";

const emptyModel: AdminModelInput = {
  title: "",
  imageUrl: "",
  category: "characters",
  price: 0,
  isDiscounted: false,
  discountPrice: 0,
  views: 0,
  comments: 0,
  stars: 0,
};

const getToken = () => {
  const authStorage = localStorage.getItem("auth-storage");

  if (!authStorage) {
    return "";
  }

  try {
    const parsed = JSON.parse(authStorage) as {
      state?: {
        token?: string;
      };
    };

    return parsed.state?.token || "";
  } catch {
    return "";
  }
};

const AdminPanel = () => {
  const [tab, setTab] = useState<Tab>("users");

  const [users, setUsers] = useState<AdminUser[]>([]);
  const [orders, setOrders] = useState<AdminOrder[]>([]);
  const [customOrders, setCustomOrders] = useState<AdminCustomOrder[]>([]);
  const [models, setModels] = useState<AdminModel[]>([]);

  const [form, setForm] = useState<AdminModelInput>(emptyModel);
  const [editingId, setEditingId] = useState<number | null>(null);

  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);

  const token = getToken();

  const loadData = useCallback(async () => {
    if (!token) {
      setError("Нет токена авторизации");
      return;
    }

    try {
      setLoading(true);
      setError("");

      const [usersData, ordersData, customOrdersData, modelsData] =
        await Promise.all([
          getUsers(token),
          getOrders(token),
          getCustomOrders(token),
          getModels(token),
        ]);

      setUsers(usersData);
      setOrders(ordersData);
      setCustomOrders(customOrdersData);
      setModels(modelsData);
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка загрузки данных");
    } finally {
      setLoading(false);
    }
  }, [token]);

  useEffect(() => {
    void loadData();
  }, [loadData]);

  const changeUserRole = async (id: number, role: AdminUser["role"]) => {
    try {
      await updateUserRole(id, role, token);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка изменения роли");
    }
  };

  const changeOrderStatus = async (id: number, status: string) => {
    try {
      await updateOrderStatus(id, status, token);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка изменения статуса");
    }
  };

  const changeCustomOrderStatus = async (id: number, status: string) => {
    try {
      await updateCustomOrderStatus(id, status, token);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка изменения статуса");
    }
  };

  const saveModel = async () => {
    try {
      if (!form.title.trim()) {
        setError("Введите название модели");
        return;
      }

      if (form.price <= 0) {
        setError("Цена должна быть больше 0");
        return;
      }

      if (editingId) {
        await updateModel(editingId, form, token);
      } else {
        await createModel(form, token);
      }

      setForm(emptyModel);
      setEditingId(null);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка сохранения модели");
    }
  };

  const editModel = (model: AdminModel) => {
    setEditingId(model.id);
    setForm({
      title: model.title,
      imageUrl: model.imageUrl,
      category: model.category,
      price: model.price,
      isDiscounted: model.isDiscounted,
      discountPrice: model.discountPrice,
      views: model.views,
      comments: model.comments,
      stars: model.stars,
    });
    setTab("models");
  };

  const removeModel = async (id: number) => {
    try {
      await deleteModel(id, token);
      await loadData();
    } catch (err) {
      setError(err instanceof Error ? err.message : "Ошибка удаления модели");
    }
  };

  return (
    <main className="mx-auto max-w-7xl px-4 py-8">
      <h1 className="mb-6 text-3xl font-bold">Админ-панель</h1>

      {error && (
        <div className="mb-4 rounded-xl bg-red-100 px-4 py-3 text-red-700">
          {error}
        </div>
      )}

      {loading && (
        <div className="mb-4 rounded-xl bg-gray-100 px-4 py-3">
          Загрузка...
        </div>
      )}

      <div className="mb-6 flex flex-wrap gap-3">
        <button
          onClick={() => setTab("users")}
          className="rounded-xl border px-4 py-2"
        >
          Пользователи
        </button>

        <button
          onClick={() => setTab("orders")}
          className="rounded-xl border px-4 py-2"
        >
          Заказы
        </button>

        <button
          onClick={() => setTab("custom")}
          className="rounded-xl border px-4 py-2"
        >
          Индивидуальные заказы
        </button>

        <button
          onClick={() => setTab("models")}
          className="rounded-xl border px-4 py-2"
        >
          Модели
        </button>
      </div>

      {tab === "users" && (
        <section className="overflow-x-auto rounded-2xl border">
          <table className="w-full min-w-175 text-left">
            <thead className="bg-gray-100">
              <tr>
                <th className="p-3">ID</th>
                <th className="p-3">Имя</th>
                <th className="p-3">Email</th>
                <th className="p-3">Роль</th>
                <th className="p-3">Дата</th>
              </tr>
            </thead>

            <tbody>
              {users.map((user) => (
                <tr key={user.id} className="border-t">
                  <td className="p-3">{user.id}</td>
                  <td className="p-3">{user.name}</td>
                  <td className="p-3">{user.email}</td>
                  <td className="p-3">
                    <select
                      value={user.role}
                      onChange={(e) =>
                        changeUserRole(
                          user.id,
                          e.target.value as AdminUser["role"],
                        )
                      }
                      className="rounded-lg border px-2 py-1"
                    >
                      <option value="user">user</option>
                      <option value="developer">developer</option>
                      <option value="admin">admin</option>
                    </select>
                  </td>
                  <td className="p-3">{user.createdAt}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </section>
      )}

      {tab === "orders" && (
        <section className="space-y-4">
          {orders.map((order) => (
            <div key={order.id} className="rounded-2xl border p-4">
              <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h2 className="font-semibold">Заказ #{order.id}</h2>
                  <p>{order.userEmail}</p>
                  <p>{order.totalPrice} ₽</p>
                  <p className="text-sm text-gray-500">{order.createdAt}</p>
                </div>

                <select
                  value={order.status}
                  onChange={(e) => changeOrderStatus(order.id, e.target.value)}
                  className="rounded-lg border px-3 py-2"
                >
                  <option value="pending">pending</option>
                  <option value="success">success</option>
                  <option value="cancelled">cancelled</option>
                </select>
              </div>

              <div className="space-y-2">
                {order.items.map((item) => (
                  <div key={item.id} className="rounded-xl bg-gray-100 p-3">
                    {item.title} × {item.quantity} — {item.price} ₽
                  </div>
                ))}
              </div>
            </div>
          ))}
        </section>
      )}

      {tab === "custom" && (
        <section className="space-y-4">
          {customOrders.map((order) => (
            <div key={order.id} className="rounded-2xl border p-4">
              <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h2 className="font-semibold">Заявка #{order.id}</h2>
                  <p>{order.userEmail}</p>
                  <p>{order.description}</p>
                  <p className="text-sm text-gray-500">{order.createdAt}</p>
                </div>

                <select
                  value={order.status}
                  onChange={(e) =>
                    changeCustomOrderStatus(order.id, e.target.value)
                  }
                  className="rounded-lg border px-3 py-2"
                >
                  <option value="pending">pending</option>
                  <option value="in_progress">in_progress</option>
                  <option value="success">success</option>
                  <option value="cancelled">cancelled</option>
                </select>
              </div>

              {order.imageUrl && (
                <img
                  src={order.imageUrl}
                  alt="custom-order"
                  className="mt-3 h-40 rounded-xl object-cover"
                />
              )}
            </div>
          ))}
        </section>
      )}

      {tab === "models" && (
        <section className="space-y-6">
          <div className="rounded-2xl border p-4">
            <h2 className="mb-4 text-xl font-semibold">
              {editingId ? "Редактировать модель" : "Добавить модель"}
            </h2>

            <div className="grid gap-3 md:grid-cols-2">
              <input
                value={form.title}
                onChange={(e) => setForm({ ...form, title: e.target.value })}
                placeholder="Название"
                className="rounded-lg border px-3 py-2"
              />

              <input
                value={form.imageUrl}
                onChange={(e) => setForm({ ...form, imageUrl: e.target.value })}
                placeholder="/images/example.png"
                className="rounded-lg border px-3 py-2"
              />

              <input
                value={form.category}
                onChange={(e) => setForm({ ...form, category: e.target.value })}
                placeholder="category"
                className="rounded-lg border px-3 py-2"
              />

              <input
                type="number"
                value={form.price}
                onChange={(e) =>
                  setForm({ ...form, price: Number(e.target.value) })
                }
                placeholder="Цена"
                className="rounded-lg border px-3 py-2"
              />

              <input
                type="number"
                value={form.discountPrice}
                onChange={(e) =>
                  setForm({ ...form, discountPrice: Number(e.target.value) })
                }
                placeholder="Цена со скидкой"
                className="rounded-lg border px-3 py-2"
              />

              <label className="flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={form.isDiscounted}
                  onChange={(e) =>
                    setForm({ ...form, isDiscounted: e.target.checked })
                  }
                />
                Скидка активна
              </label>
            </div>

            <div className="mt-4 flex gap-3">
              <button
                onClick={saveModel}
                className="rounded-xl bg-black px-5 py-2 text-white"
              >
                Сохранить
              </button>

              {editingId && (
                <button
                  onClick={() => {
                    setEditingId(null);
                    setForm(emptyModel);
                  }}
                  className="rounded-xl border px-5 py-2"
                >
                  Отмена
                </button>
              )}
            </div>
          </div>

          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
            {models.map((model) => (
              <div key={model.id} className="rounded-2xl border p-4">
                <img
                  src={model.imageUrl}
                  alt={model.title}
                  className="mb-3 h-40 w-full rounded-xl object-cover"
                />

                <h3 className="font-semibold">{model.title}</h3>
                <p>{model.category}</p>
                <p>{model.price} ₽</p>

                {model.isDiscounted && (
                  <p className="text-red-600">
                    Скидка: {model.discountPrice} ₽
                  </p>
                )}

                <div className="mt-4 flex gap-2">
                  <button
                    onClick={() => editModel(model)}
                    className="rounded-xl border px-4 py-2"
                  >
                    Изменить
                  </button>

                  <button
                    onClick={() => removeModel(model.id)}
                    className="rounded-xl bg-red-600 px-4 py-2 text-white"
                  >
                    Удалить
                  </button>
                </div>
              </div>
            ))}
          </div>
        </section>
      )}
    </main>
  );
};

export default AdminPanel;