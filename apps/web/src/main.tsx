import '@/styles.css';
import { mount } from '@/web';

const container = document.getElementById('root');
if (container === null) throw new Error('index.html has no #root element to draw into');
mount(container, window.location.origin);
