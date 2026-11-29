interface FirebaseClientConfig {
  apiKey: string;
  authDomain: string;
  projectId: string;
  appId: string;
}

function configured(value: unknown): value is FirebaseClientConfig {
  if (typeof value !== 'object' || value === null) {
    return false;
  }
  const config = value as Partial<FirebaseClientConfig>;
  return [config.apiKey, config.authDomain, config.projectId, config.appId].every(
    (item) => typeof item === 'string' && item.length > 0,
  );
}

export async function getFirebaseGoogleIDToken(): Promise<string> {
  if (!import.meta.client) {
    throw new Error('Firebase Authentication requires a browser');
  }
  const firebaseConfig = useRuntimeConfig().public.firebase;
  if (!configured(firebaseConfig)) {
    throw new Error('Firebase Authentication is not configured');
  }

  const [{ getApp, getApps, initializeApp }, authentication] = await Promise.all([
    import('firebase/app'),
    import('firebase/auth'),
  ]);
  const app = getApps().some((candidate) => candidate.name === 'aipath-auth')
    ? getApp('aipath-auth')
    : initializeApp(firebaseConfig, 'aipath-auth');
  const auth = authentication.getAuth(app);
  await authentication.setPersistence(auth, authentication.inMemoryPersistence);
  const provider = new authentication.GoogleAuthProvider();
  provider.setCustomParameters({ prompt: 'select_account' });
  const credential = await authentication.signInWithPopup(auth, provider);
  try {
    return await credential.user.getIdToken(true);
  } finally {
    await authentication.signOut(auth);
  }
}
