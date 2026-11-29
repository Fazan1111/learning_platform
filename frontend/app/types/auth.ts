export type Locale = 'en' | 'km' | 'ms' | 'ar';

export interface Profile {
  id: string;
  email: string;
  displayName: string;
  locale: Locale;
}

export type AuthMode = 'login' | 'register' | 'verify-email' | 'forgot-password' | 'reset-password';
