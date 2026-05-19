import { BrowserRouter, Routes, Route } from "react-router-dom";
import { Header } from "./components/Header";
import CarouselPrefab from "./components/Prefabs/CarouselPrefab";
import { HowItWorks } from "./components/HowItWorks";
import { Discounts } from "./components/Discounts";
import { ModelPrefab } from "./components/Prefabs/ModelPrefab";
import AboutUs from "./components/AboutUs";
import { Footer } from "./components/Footer";
import { CategoryPagePrefab } from "./components/CategoryPagePrefab";
import { ModelDetailsPage } from "./components/Prefabs/ModelDetailsPage";
import { ProfilePage } from "./ProfilePage";
import { CartPage } from "./CartPage";
import { CheckoutPage } from "./CheckoutPage";
import { CustomOrderPage } from "./CustomOrderPage";

const HomePage = () => {
  return (
    <>
      <CarouselPrefab />
      <HowItWorks />
      <Discounts />
      <ModelPrefab
        title="Персонажи"
        subtitle="3D Модели"
        category="characters"
        limit={5}
        moreLink="/characters"
      />
      <ModelPrefab
        title="Архитектуры"
        subtitle="3D Модели"
        category="architectures"
        limit={5}
        moreLink="/architectures"
      />
      <ModelPrefab
        title="Предметы"
        subtitle="3D Модели"
        category="items"
        limit={5}
        moreLink="/items"
      />
      <ModelPrefab
        title="Локации"
        subtitle="3D Модели"
        category="locations"
        limit={5}
        moreLink="/locations"
      />
      <ModelPrefab
        title="Транспорт"
        subtitle="3D Модели"
        category="transport"
        limit={5}
        moreLink="/transport"
      />

      <AboutUs />
    </>
  );
};

function App() {
  return (
    <BrowserRouter>
      <Header />
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route
          path="/characters"
          element={
            <CategoryPagePrefab title="Все Персонажи" category="characters" />
          }
        />
        <Route
          path="/architectures"
          element={
            <CategoryPagePrefab
              title="Все Архитектуры"
              category="architectures"
            />
          }
        />
        <Route
          path="/items"
          element={<CategoryPagePrefab title="Все Предметы" category="items" />}
        />
        <Route
          path="/locations"
          element={
            <CategoryPagePrefab title="Все Локации" category="locations" />
          }
        />
        <Route
          path="/transport"
          element={
            <CategoryPagePrefab title="Весь Транспорт" category="transport" />
          }
        />
        <Route
          path="/discounts"
          element={
            <CategoryPagePrefab
              title="Модели со Скидками"
              isDiscountPage={true}
            />
          }
        />
        <Route path="/models/:id" element={<ModelDetailsPage />} />
        <Route path="/profile" element={<ProfilePage />} />
        <Route path="/cart" element={<CartPage />} />
        <Route path="/checkout" element={<CheckoutPage />} />
        <Route path="/custom-order" element={<CustomOrderPage />} />
      </Routes>

      <Footer />
    </BrowserRouter>
  );
}

export default App;
