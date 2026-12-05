import { ToastContainer } from "react-toastify";
import { ProductPage } from "./pages/ProductPage";

function App() {
    return (
        <>
            <ToastContainer position="top-right" autoClose={3000} />
            <ProductPage></ProductPage>
        </>
    )
}

export default App;
