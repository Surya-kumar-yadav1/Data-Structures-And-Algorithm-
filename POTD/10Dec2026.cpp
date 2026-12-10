class Solution {
public:
    vector<int> arrayChange(vector<int>& nums, vector<vector<int>>& opr) {
        int m=opr.size(),n=nums.size();
        unordered_map<int,int> mp;
        for(int i=0;i<n;i++){
            mp[nums[i]]=i;
        }
        for(int i=0;i<m;i++){
            int x=opr[i][0];
            int ind=mp[x],ch=opr[i][1];
            nums[ind]=ch;
            mp.erase(x);
            mp[ch]=ind;
        }
        return nums;
    }
};
