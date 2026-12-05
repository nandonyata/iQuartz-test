import { useEffect, useState, type ChangeEvent, type FormEvent } from "react";
import type { Product, StockDirection } from "../api/types";
import { adjustStock, APIError, getProducts } from "../api/client";
import { toast } from "react-toastify";
import { useNavigate } from "react-router-dom";
import { formatRupiah } from "../utils/format";

type ProductFilter = "all" | "active" | "inactive" | "low";

function formatLastMovement(lastMovementAt: string | null) {
    if (lastMovementAt === null) {
        return "Never";
    }

    const minutes = Math.floor(
        (Date.now() - Date.parse(lastMovementAt)) / 60_000,
        // parse both date into milliseconds and substract
        // 60_000 means 60,000 milliseconds, one minute.
        // Math.floor removes decimal part.
        // 2.8 minutes -> 2 minutes
    );

    if (minutes < 1) return "Now";
    if (minutes < 60) return `${minutes}m ago`;
    if (minutes < 1_440) return `${Math.floor(minutes / 60)}h ago`;
    return `${Math.floor(minutes / 1_440)}d ago`;
}

export function ProductPage() {
    const navigate = useNavigate();

    const [products, setProducts] = useState<Product[]>([]);
    const [summaryProducts, setSummaryProducts] = useState<Product[]>([]);
    const [summaryTotal, setSummaryTotal] = useState(0);
    const [page, setPage] = useState<number>(1);
    const [limit, setLimit] = useState<number>(5);
    const [totalProduct, setTotalProduct] = useState<number>(0);
    const [searchInput, setSearchInput] = useState("");
    const [search, setSearch] = useState("");
    const [filter, setFilter] = useState<ProductFilter>("all");

    // for updating stock
    const [selectedProduct, setSelectedProduct] = useState<Product | null>(
        null,
    );
    const [direction, setDirection] = useState<string>("in");
    const [quantity, setQuantity] = useState<number>(1);
    const [note, setNote] = useState<string>("");
    const [saving, setSaving] = useState(false);
    const [stockError, setStockError] = useState<string | null>(null);
    const [reload, setReload] = useState(0);

    useEffect(() => {
        async function loadProducts() {
            try {
                const [response, summaryResponse] = await Promise.all([
                    getProducts(search, page, limit),
                    getProducts("", 1, 1000),
                ]);

                setProducts(response.data);
                setTotalProduct(response.total);
                setSummaryProducts(summaryResponse.data);
                setSummaryTotal(summaryResponse.total);
            } catch {
                toast.error("Error fetching products");
            }
        }

        void loadProducts();
    }, [search, page, limit, reload]);

    const totalPages = Math.max(1, Math.ceil(totalProduct / limit));
    const activeProducts = summaryProducts.filter((product) => product.is_active).length;
    const lowStockProducts = summaryProducts.filter((product) => product.stock <= 10).length;
    const totalStockValue = summaryProducts.reduce(
        (total, product) => total + product.price * product.stock,
        0,
    );
    const filteredProducts = products.filter((product) => {
        if (filter === "active") return product.is_active;
        if (filter === "inactive") return !product.is_active;
        if (filter === "low") return product.stock <= 10;
        return true;
    });

    function handleSearch(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setPage(1);
        setSearch(searchInput);
    }

    function handleLimitChange(event: ChangeEvent<HTMLSelectElement>) {
        setLimit(Number(event.target.value));
        setPage(1);
    }

    async function handleStockSubmit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        const qty = Number(quantity);
        if (!Number.isInteger(qty) || qty <= 0) {
            setStockError("Quantity must be an integer greater than 0.");
            return;
        }

        if (selectedProduct === null) return;

        setSaving(true);
        setStockError(null);

        try {
            await adjustStock(
                selectedProduct.ID,
                direction as StockDirection,
                qty,
                note,
            );

            setSelectedProduct(null);
            setReload((currentReload) => currentReload + 1);
            setSelectedProduct(null);
        } catch (err) {
            if (
                err instanceof APIError &&
                err.body.code === "INSUFFICIENT_STOCK"
            ) {
                setStockError(
                    `Only ${err.body.available} units are available.`,
                );
                toast.warn(`Only ${err.body.available} units are available.`);
            } else {
                setStockError("Could not adjust stock.");
                toast.warn("Could not adjust stock");
            }
        } finally {
            setSaving(false);
        }
    }

    function openStockModal(product: Product) {
        toast.info("Scroll down to see the form");

        setSelectedProduct(product);
        setDirection("in");
        setQuantity(1);
        setNote("");
        setStockError(null);
    }

    return (
        <div>
            <h1>Products</h1>

            {/*<Link to="/orders/new">
              Create New Order
            </Link>*/}
            <button type="button" onClick={() => navigate("/orders/new")}>
                Create Order
            </button>
            <br />
            <br />

            <table border={1} cellPadding={10}>
                <thead>
                    <tr>
                        <th>Total products</th>
                        <th>Active products</th>
                        <th>Total stock value</th>
                        <th>Low stock</th>
                    </tr>
                </thead>
                <tbody>
                    <tr>
                        <td>{summaryTotal}</td>
                        <td>{activeProducts}</td>
                        <td>{formatRupiah(totalStockValue)}</td>
                        <td>{lowStockProducts}</td>
                    </tr>
                </tbody>
            </table>

            <br />

            <form onSubmit={handleSearch}>
                <label htmlFor="search">Search:</label>
                <input
                    type="text"
                    id="search"
                    name="q"
                    placeholder="search by SKU or name"
                    value={searchInput}
                    onChange={(event) => setSearchInput(event.target.value)}
                />
                <button type="submit">Search</button>
                <br />
                <label htmlFor="limit">Show:</label>
                <select
                    id="limit"
                    name="limit"
                    value={limit}
                    onChange={handleLimitChange}
                >
                    <option value="5">5</option>
                    <option value="10">10</option>
                    <option value="20">20</option>
                </select>
                per page
            </form>

            <p>
                <button type="button" onClick={() => setFilter("all")}>All</button>
                <button type="button" onClick={() => setFilter("active")}>Active</button>
                <button type="button" onClick={() => setFilter("inactive")}>Inactive</button>
                <button type="button" onClick={() => setFilter("low")}>Low stock</button>
            </p>

            <table border={1} cellPadding={10}>
                <thead>
                    <tr>
                        <th>SKU</th>
                        <th>Name</th>
                        <th>Price</th>
                        <th>Stock</th>
                        <th>Status</th>
                        <th>Last Movement</th>
                        <th>Action</th>
                    </tr>
                </thead>
                <tbody>
                    {filteredProducts.map((p) => (
                        <tr key={p.ID}>
                            <td>{p.sku}</td>
                            <td>{p.name}</td>
                            <td>{formatRupiah(p.price)}</td>
                            <td>{p.stock}</td>
                            <td>
                                <span className={p.is_active ? "status-active" : "status-inactive"}>
                                    {p.is_active ? "Active" : "Inactive"}
                                </span>
                            </td>
                            <td>{formatLastMovement(p.last_movement_at)}</td>
                            <td>
                                <button
                                    type="button"
                                    onClick={() => openStockModal(p)}
                                >
                                    Adjust Stock
                                </button>
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>

            <p>total products: {totalProduct}</p>

            <p>
                <button
                    type="button"
                    disabled={page === 1}
                    onClick={() => setPage((currentPage) => currentPage - 1)}
                >
                    ←
                </button>
                <b>
                    {page} / {totalPages}
                </b>
                <button
                    type="button"
                    disabled={page === totalPages}
                    onClick={() => setPage((currentPage) => currentPage + 1)}
                >
                    →
                </button>
            </p>

            {selectedProduct !== null ? (
                <form onSubmit={handleStockSubmit}>
                    <br />
                    <br />
                    <h2>Adjust {selectedProduct.name}</h2>

                    {stockError !== null && <p>{stockError}</p>}

                    <label htmlFor="">
                        Direction
                        <select
                            name=""
                            id=""
                            value={direction}
                            onChange={(event) => {
                                setDirection(
                                    event.target.value as "in" | "out",
                                );
                            }}
                        >
                            <option value="in">Stock in</option>
                            <option value="out">Stock out</option>
                        </select>
                    </label>

                    <br />
                    <label>
                        Quantity
                        <input
                            type="number"
                            // min="1"
                            value={quantity}
                            onChange={(event) =>
                                setQuantity(+event.target.value)
                            }
                        />
                    </label>

                    <br />
                    <label>
                        Note
                        <textarea
                            value={note}
                            onChange={(event) => setNote(event.target.value)}
                        />
                    </label>

                    <br />
                    <button type="submit" disabled={saving}>
                        Save
                    </button>

                    <button
                        type="button"
                        disabled={saving}
                        onClick={() => {
                            setSelectedProduct(null);
                            setStockError(null);
                        }}
                    >
                        Cancel
                    </button>
                </form>
            ) : null}
        </div>
    );
}
