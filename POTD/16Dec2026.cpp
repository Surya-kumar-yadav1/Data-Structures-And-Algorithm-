class Solution {
public:
    int longestSubarray(vector<int>& nums) {
        int n=nums.size();
        int ans=1;
        if(n==1) return 1;
        if(n==2) return 2;
        vector<int> pref(n,0),suff(n,0);
        pref[0]=1;
        suff[n-1]=1;
        for(int i=1;i<n;i++){
            pref[i]=(nums[i-1]<=nums[i]?pref[i-1]+1:1);
            ans=max(ans,pref[i]);
        }
        for(int i=n-2;i>=0;i--)
            suff[i]=(nums[i]<=nums[i+1]?suff[i+1]+1:1);
        
        for(int i=0;i<n;i++){
            if(i>0){ans=max(ans,pref[i-1]+1);}
            if(i<n-1){ans=max(ans,suff[i+1]+1);}
            if(i>0 && i<n-1 && nums[i-1]<=nums[i+1]){
                ans=max(ans,pref[i-1]+suff[i+1]+1);
            }
        }
        return ans;
    }
};
