import { createApp } from 'vue';
import App from './App.vue';
import router from './router';
import store from './store';
import ajax from './services/ajax';
import jigsaw from './jigsaw';

ajax.onError((err) => {
  if (err.response.status === 401) {
    document.location.href = '/';
  }
});

createApp(App).use(router).use(store).use(jigsaw, { store }).mount('#app');
