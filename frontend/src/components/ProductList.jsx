import React from 'react';

function ProductList({ products, loading, error, onReload }) {
  if (loading) return <div>Loading products...</div>;
  if (error) return <div style={{ color: 'red' }}>Error: {error} <button onClick={onReload}>Retry</button></div>;
  if (!products.length) return <div>No products found.</div>;

  return (
    <div className="product-list">
      {products.map((product) => (
        <div className="product-card" key={product.id}>
          <img src={product.imgUrl} alt={product.title} />
          <div className="product-info">
            <div className="product-title">{product.title}</div>
            <div className="product-desc">{product.description}</div>
            <div className="product-price">${product.price.toFixed(2)}</div>
          </div>
        </div>
      ))}
    </div>
  );
}

export default ProductList; 