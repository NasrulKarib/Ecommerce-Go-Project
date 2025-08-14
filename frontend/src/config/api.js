// API Configuration
const API_CONFIG = {
  BASE_URL: 'http://localhost:8080',
  ENDPOINTS: {
    PRODUCTS: '/products',
    CREATE_PRODUCT: '/products',
    // Future endpoints can be added here
    // UPDATE_PRODUCT: '/products',
    // DELETE_PRODUCT: '/products',
    // AUTH: '/auth',
  }
};

// Helper function to build full API URLs
export const buildApiUrl = (endpoint) => {
  return `${API_CONFIG.BASE_URL}${endpoint}`;
};

// Export individual URLs for convenience
export const API_URLS = {
  PRODUCTS: buildApiUrl(API_CONFIG.ENDPOINTS.PRODUCTS),
  CREATE_PRODUCT: buildApiUrl(API_CONFIG.ENDPOINTS.CREATE_PRODUCT),
};

export default API_CONFIG;
