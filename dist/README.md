# Distribuição

O ambiente mantido para uso local em 2026 é o Docker Compose descrito no [README](../README.md). A compilação local usa Go com CGO e um compilador C.

Os demais empacotamentos multiplataforma são experimentais e não fazem parte da imagem Docker. Os alvos antigos dependem de ferramentas adicionais, como goprod. Não foram validados com a versão web de 2026.

## Android (APK de teste)

O aplicativo em `android/` executa o servidor Go no próprio aparelho e mostra a interface em uma WebView. Requer Android 8 ou mais novo.

Para compilar, instale Go 1.27 e o Android Studio. No SDK Manager, inclua a plataforma Android 36 e o NDK 28.2.13676358. Depois execute na raiz do projeto:

    make android

O resultado fica em `build/apk/jwstudy-debug.apk`, para celulares arm64. Para incluir também o emulador, use `dist/android/build-apk.sh arm64-v8a x86_64`. Se o SDK não estiver em `~/Android/Sdk`, defina `ANDROID_HOME`.

Com a depuração USB ativada no celular, instale com:

    adb install -r build/apk/jwstudy-debug.apk

Para ver as mensagens do servidor, use `adb logcat -s JWStudy`.

O servidor atende em 127.0.0.1:8080, endereço que outros aplicativos do aparelho também alcançam. Por isso o aplicativo cria um código a cada execução (`JW_TOKEN`) e o servidor recusa qualquer pedido sem ele. Com `JW_PARENT_PIPE=1`, o servidor se encerra junto com o aplicativo.

Limitações: o APK usa a assinatura de depuração e não serve para publicação.
