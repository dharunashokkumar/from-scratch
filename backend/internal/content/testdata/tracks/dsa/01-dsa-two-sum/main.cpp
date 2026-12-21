#include <bits/stdc++.h>
using namespace std;
int main(){ int n,t; cin>>n>>t; vector<int>a(n); for(auto&x:a)cin>>x;
  unordered_map<int,int> m; for(int i=0;i<n;i++){ if(m.count(t-a[i])){cout<<m[t-a[i]]<<" "<<i<<"\n";return 0;} m[a[i]]=i;} cout<<"-1\n"; }
