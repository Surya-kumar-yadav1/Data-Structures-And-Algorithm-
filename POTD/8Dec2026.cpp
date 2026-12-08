//2256. Minimum Average Difference
//Time Complexity : O(n)
//Space Complexity : O(1)
class Solution {
public:
    using vint=vector<int>;
    using ll=long long;
    int minimumAverageDifference(vector<int>& nums) {
        int n=nums.size();
        ll sum=accumulate(nums.begin(),nums.end(),0LL);
        ll res=0,prefSum=0,mini=LLONG_MAX;
        for(int i=0;i<n;i++){
            prefSum+=nums[i];
            ll avgL=(prefSum*1LL/(i+1LL));
            ll avgR=0;
            if(n-i-1!=0) {
                avgR=1LL*((sum-prefSum*1LL)/(n-1-i));
            }
            ll diff=abs(avgL-avgR);
            if(diff<mini){
                mini=diff;
                res=i;
            }
        }
        return res;
    }
};
