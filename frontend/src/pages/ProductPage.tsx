import { useEffect, useState, type ChangeEvent, type FormEvent } from "react";
import type { Product } from "../api/types";
import { getProducts } from "../api/client";
import { toast } from "react-toastify";
import { formatRupiah } from "../utils/format";

export function ProductPage() {
    const [products, setProducts] = useState<Product[]>([]);
    const [page, setPage] = useState<number>(1);
    const [limit, setLimit] = useState<number>(5);
    const [totalProduct, setTotalProduct] = useState<number>(0);
    const [searchInput, setSearchInput] = useState("");
    const [search, setSearch] = useState("");

    // for updating stock
    const [selectedProduct, setSelectedProduct] = useState<Product | null>(
        null,
    );
    const [direction, setDirection] = useState<string>("in");
    const [quantity, setQuantity] = useState<number>(1);
    const [note, setNote] = useState<string>("");
    // const [saving, setSaving] = useState(false);
    // const [stockError, setStockError] = useState<string | null>(null);

    useEffect(() => {
        async function loadProducts() {
            try {
                const response = await getProducts(search, page, limit);

                setProducts(response.data);
                setTotalProduct(response.total);
            } catch {
                toast.error("Error fetching products");
            }
        }

        void loadProducts();
    }, [search, page, limit]);

    const totalPages = Math.max(1, Math.ceil(totalProduct / limit));

    function handleSearch(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setPage(1);
        setSearch(searchInput);
    }

    function handleLimitChange(event: ChangeEvent<HTMLSelectElement>) {
        setLimit(Number(event.target.value));
        setPage(1);
    }

    return (
        <div>
            <h1>Products</h1>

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

            <table border={1} cellPadding={10}>
                <thead>
                    <tr>
                        <th>SKU</th>
                        <th>Name</th>
                        <th>Price</th>
                        <th>Stock Status</th>
                        <th>Last Movement</th>
                        <th>Action</th>
                    </tr>
                </thead>
                <tbody>
                    {products.map((p) => (
                        <tr key={p.ID}>
                            <td>{p.sku}</td>
                            <td>{p.name}</td>
                            <td>Rp {p.price}</td>
                            <td>Stock ({p.stock})</td>
                            <td>-</td>
                            <td>
                                <button
                                    type="button"
                                    onClick={() => setSelectedProduct(p)}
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
                <b>{page} / {totalPages}</b>
                <button
                    type="button"
                    disabled={page === totalPages}
                    onClick={() => setPage((currentPage) => currentPage + 1)}
                >
                    →
                </button>
            </p>

            {selectedProduct !== null ? (
                <form>
                    <h2>Adjust {selectedProduct.name}</h2>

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

                    <label>
                        Quantity
                        <input
                            type="number"
                            min="1"
                            value={quantity}
                            onChange={(event) =>
                                setQuantity(+event.target.value)
                            }
                        />
                    </label>

                    <label>
                        Note
                        <textarea
                            value={note}
                            onChange={(event) => setNote(event.target.value)}
                        />
                    </label>

                    <button type="submit">Save</button>
                </form>
            ) : null}

        </div>
    );
}
