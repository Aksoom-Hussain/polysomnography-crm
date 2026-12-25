import '../css/app.css';
import { createInertiaApp } from '@inertiajs/react';

import './components/theme';
import { APP_NAME } from './components/ui';

void createInertiaApp({
    title: (title) => (title ? `${title} · ${APP_NAME}` : APP_NAME),
    serverHead: true,
    progress: {
        color: '#257de0',
    },
});
