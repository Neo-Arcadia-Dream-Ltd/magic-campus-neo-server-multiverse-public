// Windows transport for Creator Studio. The bearer token and payload arrive via stdin.
#define WIN32_LEAN_AND_MEAN
#include <windows.h>
#include <winhttp.h>
#include <io.h>
#include <fcntl.h>
#include <iostream>
#include <string>
#include <vector>

struct Handle {
    HINTERNET value;
    ~Handle() { if (value) WinHttpCloseHandle(value); }
};

int wmain(int argc, wchar_t** argv) {
    if (argc != 2) return 2;
    std::wstring origin(argv[1]);
    URL_COMPONENTS url{};
    url.dwStructSize = sizeof(url);
    url.dwHostNameLength = url.dwUrlPathLength = url.dwExtraInfoLength = DWORD(-1);
    url.dwUserNameLength = url.dwPasswordLength = DWORD(-1);
    if (!WinHttpCrackUrl(origin.c_str(), 0, 0, &url) || !url.dwHostNameLength ||
        url.dwUrlPathLength || url.dwExtraInfoLength || url.dwUserNameLength ||
        url.dwPasswordLength) return 2;
    std::wstring host(url.lpszHostName, url.dwHostNameLength);
#ifdef NEO_LOOPBACK_TEST
    if (host != L"127.0.0.1" || url.nScheme != INTERNET_SCHEME_HTTP) return 2;
    constexpr DWORD flags = 0;
#else
    if (url.nScheme != INTERNET_SCHEME_HTTPS) return 2;
    constexpr DWORD flags = WINHTTP_FLAG_SECURE;
#endif
    _setmode(_fileno(stdin), _O_BINARY);
    std::string token;
    if (!std::getline(std::cin, token) || token.empty() || token.size()>8192 ||
        token.find_first_not_of("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~+/=")!=std::string::npos) return 2;
    std::vector<char> data;
    char buf[65536];
    while (std::cin.read(buf,sizeof(buf)) || std::cin.gcount()) {
        data.insert(data.end(),buf,buf+std::cin.gcount());
        if (data.size()>29*1024*1024) return 2;
    }
    if (data.empty() || !std::cin.eof()) return 2;
    Handle session{WinHttpOpen(L"NeoCreator/1",WINHTTP_ACCESS_TYPE_NO_PROXY,nullptr,nullptr,0)};
    if (!session.value || !WinHttpSetTimeouts(session.value,5000,8000,30000,30000)) return 3;
    Handle connection{WinHttpConnect(session.value,host.c_str(),url.nPort,0)};
    if (!connection.value) return 3;
    Handle request{WinHttpOpenRequest(connection.value,L"POST",L"/v1/components",nullptr,nullptr,nullptr,flags)};
    DWORD redirects = WINHTTP_OPTION_REDIRECT_POLICY_NEVER;
    if (!request.value || !WinHttpSetOption(request.value,WINHTTP_OPTION_REDIRECT_POLICY,&redirects,sizeof(redirects))) return 3;
    std::wstring headers=L"Content-Type: application/json\r\nAuthorization: Bearer ";
    headers.append(token.begin(),token.end());
    headers+=L"\r\n";
    DWORD size=static_cast<DWORD>(data.size());
    if (!WinHttpSendRequest(request.value,headers.c_str(),static_cast<DWORD>(headers.size()),
                            data.data(),size,size,0) || !WinHttpReceiveResponse(request.value,nullptr)) return 4;
    DWORD status=0, length=sizeof(status);
    if (!WinHttpQueryHeaders(request.value,WINHTTP_QUERY_STATUS_CODE|WINHTTP_QUERY_FLAG_NUMBER,
                             nullptr,&status,&length,nullptr)) return 4;
    return status==201 || status==204 ? 0 : 5;
}
