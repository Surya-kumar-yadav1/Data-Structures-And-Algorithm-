class Solution {
public:
    int firstMatchingIndex(string s) {
        int n=s.size();
        int ans=-1;
        for(int i=0;i<n/2;i++){
            if(s[i]==s[n-i-1]) {
                
                ans=i;
                break;
            }
        }
        if(ans==-1 && n%2!=0){
            return (n/2);
        }
        return ans;
    }
};
